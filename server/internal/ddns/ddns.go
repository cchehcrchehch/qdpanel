package ddns

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"qdpanel/internal/kvstore"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

var ipEndpoints = []string{
	"https://api.ipify.org",
	"https://ifconfig.me/ip",
	"https://ip.sb",
	"https://api.ip.sb/ip",
}

// PublicIP 依次尝试多个公网 IP 服务
func PublicIP() (string, error) {
	var lastErr error
	for _, endpoint := range ipEndpoints {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "QdPanel-DDNS")
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		resp.Body.Close()
		ip := strings.TrimSpace(string(body))
		if resp.StatusCode == 200 && looksLikeIP(ip) {
			return ip, nil
		}
		lastErr = fmt.Errorf("%s 返回异常", endpoint)
	}
	if lastErr == nil {
		lastErr = errors.New("所有公网 IP 接口均不可用")
	}
	return "", lastErr
}

func looksLikeIP(s string) bool {
	if s == "" || len(s) > 45 {
		return false
	}
	if strings.ContainsAny(s, " \n\t<>") {
		return false
	}
	return strings.Count(s, ".") == 3 || strings.Contains(s, ":")
}

// Sync 按记录类型更新 DNS，返回新的 IP
func Sync(rec kvstore.DDNSRecord, ip string) (string, error) {
	if ip == "" {
		var err error
		ip, err = PublicIP()
		if err != nil {
			return "", err
		}
	}
	switch rec.Provider {
	case "cloudflare":
		return ip, updateCloudflare(rec, ip)
	case "dnspod":
		return ip, updateDNSPod(rec, ip)
	case "namesilo":
		return ip, updateNameSilo(rec, ip)
	case "aliyun":
		return ip, updateAliyun(rec, ip)
	case "huaweicloud":
		return ip, updateHuawei(rec, ip)
	case "webhook":
		return ip, updateWebhook(rec, ip)
	default:
		return "", errors.New("不支持的 DNS 服务商: " + rec.Provider)
	}
}

func splitDomain(domain string) (root, sub string) {
	parts := strings.Split(strings.TrimSuffix(domain, "."), ".")
	if len(parts) < 2 {
		return domain, "@"
	}
	root = parts[len(parts)-2] + "." + parts[len(parts)-1]
	sub = strings.Join(parts[:len(parts)-2], ".")
	if sub == "" {
		sub = "@"
	}
	return root, sub
}

func peekSecret(token string) (string, string) {
	parts := strings.SplitN(token, ",", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

func aliyunEscape(s string) string {
	e := url.QueryEscape(s)
	e = strings.ReplaceAll(e, "+", "%20")
	e = strings.ReplaceAll(e, "*", "%2A")
	e = strings.ReplaceAll(e, "%7E", "~")
	return e
}

func aliyunCall(ak, sk string, actionParams map[string]string) ([]byte, error) {
	params := map[string]string{
		"Format":           "JSON",
		"Version":          "2015-01-09",
		"AccessKeyId":      ak,
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureVersion": "1.0",
		"SignatureNonce":   fmt.Sprintf("%d", time.Now().UnixNano()),
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}
	for k, v := range actionParams {
		params[k] = v
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var canonical strings.Builder
	for i, k := range keys {
		if i > 0 {
			canonical.WriteString("&")
		}
		canonical.WriteString(aliyunEscape(k))
		canonical.WriteString("=")
		canonical.WriteString(aliyunEscape(params[k]))
	}
	stringToSign := "GET&%2F&" + aliyunEscape(canonical.String())
	mac := hmac.New(sha1.New, []byte(sk+"&"))
	mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	query := canonical.String() + "&Signature=" + aliyunEscape(signature)
	req, err := http.NewRequest(http.MethodGet, "https://alidns.aliyuncs.com/?"+query, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("阿里云 DNS 返回 %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	return body, nil
}

func updateAliyun(rec kvstore.DDNSRecord, ip string) error {
	ak, sk := peekSecret(rec.Token)
	if ak == "" || sk == "" {
		return errors.New("阿里云需要 AccessKeyId,AccessKeySecret")
	}
	root, sub := splitDomain(rec.Domain)
	kind := rec.RecordType
	if kind == "" {
		kind = "A"
	}

	recordID := rec.RecordID
	if recordID == "" {
		body, err := aliyunCall(ak, sk, map[string]string{
			"Action": "DescribeDomainRecords", "DomainName": root, "RRKeyWord": sub, "Type": kind,
		})
		if err != nil {
			return err
		}
		var resp struct {
			DomainRecords struct {
				Record []struct {
					RecordID string `json:"RecordId"`
					RR       string `json:"RR"`
					Type     string `json:"Type"`
				} `json:"Record"`
			} `json:"DomainRecords"`
		}
		if json.Unmarshal(body, &resp) != nil {
			return errors.New("阿里云响应解析失败")
		}
		for _, item := range resp.DomainRecords.Record {
			if item.RR == sub && item.Type == kind {
				recordID = item.RecordID
				break
			}
		}
		if recordID == "" {
			return errors.New("未在阿里云找到对应解析记录")
		}
	}

	_, err := aliyunCall(ak, sk, map[string]string{
		"Action": "UpdateDomainRecord", "RecordId": recordID, "RR": sub, "Type": kind, "Value": ip,
	})
	return err
}

func updateHuawei(rec kvstore.DDNSRecord, ip string) error {
	ak, sk := peekSecret(rec.Token)
	if ak == "" || sk == "" {
		return errors.New("华为云需要 AccessKey,SecretKey")
	}
	root, sub := splitDomain(rec.Domain)
	fqdn := strings.TrimSuffix(rec.Domain, ".") + "."
	kind := rec.RecordType
	if kind == "" {
		kind = "A"
	}
	zoneID := rec.ZoneID
	recordID := rec.RecordID

	if zoneID == "" {
		body, err := hwRequest(ak, sk, http.MethodGet, fmt.Sprintf("/v2/zones?name=%s", url.QueryEscape(root+".")), nil)
		if err != nil {
			return err
		}
		var resp struct {
			Zones []struct {
				ID string `json:"id"`
			} `json:"zones"`
		}
		if json.Unmarshal(body, &resp) != nil || len(resp.Zones) == 0 {
			return errors.New("未找到华为云 Zone，请在面板填写 Zone ID")
		}
		zoneID = resp.Zones[0].ID
	}

	if recordID == "" {
		body, err := hwRequest(ak, sk, http.MethodGet, fmt.Sprintf("/v2/zones/%s/recordsets?name=%s", zoneID, url.QueryEscape(fqdn)), nil)
		if err != nil {
			return err
		}
		var resp struct {
			RecordSets []struct {
				ID      string   `json:"id"`
				Name    string   `json:"name"`
				Type    string   `json:"type"`
				Records []string `json:"records"`
			} `json:"recordsets"`
		}
		if json.Unmarshal(body, &resp) != nil {
			return errors.New("华为云响应解析失败")
		}
		for _, item := range resp.RecordSets {
			if strings.TrimSuffix(item.Name, ".") == strings.TrimSuffix(fqdn, ".") && item.Type == kind {
				recordID = item.ID
				break
			}
		}
		if recordID == "" {
			return errors.New("未在华为云找到对应记录集")
		}
	}

	payload, _ := json.Marshal(map[string]any{
		"name": fqdn, "type": kind, "records": []string{ip}, "ttl": 300,
	})
	_, err := hwRequest(ak, sk, http.MethodPut, fmt.Sprintf("/v2/zones/%s/recordsets/%s", zoneID, recordID), payload)
	if err != nil {
		return err
	}
	_ = sub
	return nil
}

func hwRequest(ak, sk, method, pathAndQuery string, body []byte) ([]byte, error) {
	host := "dns.myhuaweicloud.com"
	sdkDate := time.Now().UTC().Format("20060102T150405Z")
	sha256Hex := func(b []byte) string {
		h := sha256.Sum256(b)
		return hex.EncodeToString(h[:])
	}
	canonicalHeaders := fmt.Sprintf("host:%s\nx-sdk-date:%s\n", host, sdkDate)
	signedHeaders := "host;x-sdk-date"
	canonicalRequest := strings.Join([]string{
		method, pathAndQuery, "", canonicalHeaders, signedHeaders, sha256Hex(body),
	}, "\n")
	stringToSign := "SDK-HMAC-SHA256\n" + sdkDate + "\n" + sha256Hex([]byte(canonicalRequest))
	mac := hmac.New(sha256.New, []byte(sk))
	mac.Write([]byte(stringToSign))
	signature := hex.EncodeToString(mac.Sum(nil))
	auth := fmt.Sprintf("SDK-HMAC-SHA256 Access=%s, SignedHeaders=%s, Signature=%s", ak, signedHeaders, signature)

	req, err := http.NewRequest(method, "https://"+host+pathAndQuery, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Host", host)
	req.Header.Set("X-Sdk-Date", sdkDate)
	req.Header.Set("Authorization", auth)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("华为云 DNS 返回 %d: %s", resp.StatusCode, truncate(string(raw), 200))
	}
	return raw, nil
}

type cfRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

func cfRequest(method, url, token string, body any) ([]byte, int, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return data, resp.StatusCode, nil
}

func updateCloudflare(rec kvstore.DDNSRecord, ip string) error {
	if rec.Token == "" {
		return errors.New("Cloudflare 需要 API Token")
	}
	if rec.Domain == "" {
		return errors.New("请填写域名")
	}
	zoneID := rec.ZoneID
	recordID := rec.RecordID

	if zoneID == "" || recordID == "" {
		// 尝试自动查询 zone 与记录
		parts := strings.Split(rec.Domain, ".")
		if len(parts) < 2 {
			return errors.New("域名格式不正确")
		}
		root := parts[len(parts)-2] + "." + parts[len(parts)-1]
		data, code, err := cfRequest(http.MethodGet, "https://api.cloudflare.com/client/v4/zones?name="+root, rec.Token, nil)
		if err != nil {
			return err
		}
		if code != 200 {
			return fmt.Errorf("查询 zone 失败（%d）", code)
		}
		var zoneResp struct {
			Result []struct {
				ID string `json:"id"`
			} `json:"result"`
		}
		if json.Unmarshal(data, &zoneResp) != nil || len(zoneResp.Result) == 0 {
			return errors.New("未找到该域名对应的 Cloudflare Zone，请手动填写 Zone ID")
		}
		zoneID = zoneResp.Result[0].ID

		kind := rec.RecordType
		if kind == "" {
			kind = "A"
		}
		data, code, err = cfRequest(http.MethodGet, fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records?name=%s&type=%s", zoneID, rec.Domain, kind), rec.Token, nil)
		if err != nil {
			return err
		}
		if code != 200 {
			return fmt.Errorf("查询 DNS 记录失败（%d）", code)
		}
		var recResp struct {
			Result []cfRecord `json:"result"`
		}
		if json.Unmarshal(data, &recResp) != nil || len(recResp.Result) == 0 {
			return errors.New("未找到对应的 DNS 记录，请手动填写 Record ID")
		}
		recordID = recResp.Result[0].ID
	}

	kind := rec.RecordType
	if kind == "" {
		kind = "A"
	}
	payload := map[string]any{
		"type":    kind,
		"name":    rec.Domain,
		"content": ip,
		"ttl":     120,
	}
	body, code, err := cfRequest(http.MethodPut,
		fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/dns_records/%s", zoneID, recordID), rec.Token, payload)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("Cloudflare 更新失败（%d）: %s", code, truncate(string(body), 200))
	}
	return nil
}

func updateDNSPod(rec kvstore.DDNSRecord, ip string) error {
	if rec.Token == "" {
		return errors.New("DNSPod 需要 API Token（ID,Token）")
	}
	parts := strings.Split(rec.Domain, ".")
	if len(parts) < 2 {
		return errors.New("域名格式不正确")
	}
	root, sub := parts[len(parts)-2]+"."+parts[len(parts)-1], strings.Join(parts[:len(parts)-2], ".")
	if sub == "" {
		sub = "@"
	}

	form := url.Values{}
	form.Set("login_token", rec.Token)
	form.Set("format", "json")
	form.Set("domain", root)
	form.Set("sub_domain", sub)

	recordID := rec.RecordID
	if recordID == "" {
		form.Set("record_type", rec.RecordType)
		body, status, err := postForm("https://dnsapi.cn/Record.List", form)
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("DNSPod 查询失败（%d）", status)
		}
		var resp struct {
			Status  struct{ Code string `json:"code"` } `json:"status"`
			Records []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"records"`
		}
		if json.Unmarshal(body, &resp) != nil {
			return errors.New("DNSPod 响应解析失败")
		}
		if resp.Status.Code != "1" {
			return errors.New("DNSPod 返回异常: " + truncate(string(body), 160))
		}
		for _, item := range resp.Records {
			if item.Type == rec.RecordType && (item.Name == sub || item.Name == rec.Name) {
				recordID = item.ID
				break
			}
		}
		if recordID == "" {
			return errors.New("未在 DNSPod 找到对应记录")
		}
	}

	form.Set("record_id", recordID)
	form.Set("record_type", rec.RecordType)
	form.Set("record_line", "默认")
	form.Set("value", ip)
	body, status, err := postForm("https://dnsapi.cn/Record.Modify", form)
	if err != nil {
		return err
	}
	if status != 200 || !bytes.Contains(body, []byte(`"code":"1"`)) {
		return fmt.Errorf("DNSPod 更新失败: %s", truncate(string(body), 200))
	}
	return nil
}

func postForm(endpoint string, form url.Values) ([]byte, int, error) {
	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "QdPanel-DDNS")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return body, resp.StatusCode, nil
}

func updateNameSilo(rec kvstore.DDNSRecord, ip string) error {
	if rec.Token == "" {
		return errors.New("NameSilo 需要 API Key")
	}
	parts := strings.Split(rec.Domain, ".")
	if len(parts) < 2 {
		return errors.New("域名格式不正确")
	}
	root := parts[len(parts)-2] + "." + parts[len(parts)-1]
	sub := strings.Join(parts[:len(parts)-2], ".")
	if sub == "" {
		sub = ""
	}

	rrhost := sub
	if rrhost == "" {
		rrhost = ""
	}

	listURL := fmt.Sprintf("https://www.namesilo.com/api/dnsListRecords?version=1&type=xml&key=%s&domain=%s", url.QueryEscape(rec.Token), url.QueryEscape(root))
	resp, err := httpClient.Get(listURL)
	if err != nil {
		return err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()

	recordID := rec.RecordID
	if recordID == "" {
		blocks := strings.Split(string(body), "<record>")
		for _, block := range blocks {
			if !strings.Contains(block, "<type>"+rec.RecordType+"</type>") {
				continue
			}
			host := between(block, "<host>", "</host>")
			if !strings.EqualFold(host, rrhost) {
				continue
			}
			recordID = between(block, "<record_id>", "</record_id>")
			if recordID != "" {
				break
			}
		}
		if recordID == "" {
			return errors.New("未在 NameSilo 找到对应记录")
		}
	}

	updateURL := fmt.Sprintf("https://www.namesilo.com/api/dnsUpdateRecord?version=1&type=xml&key=%s&domain=%s&rrid=%s&rrhost=%s&rrvalue=%s&rrttl=3600",
		url.QueryEscape(rec.Token), url.QueryEscape(root), url.QueryEscape(recordID), url.QueryEscape(rrhost), url.QueryEscape(ip))
	resp2, err := httpClient.Get(updateURL)
	if err != nil {
		return err
	}
	defer resp2.Body.Close()
	upd, _ := io.ReadAll(io.LimitReader(resp2.Body, 4096))
	if !bytes.Contains(upd, []byte("<code>300</code>")) {
		return fmt.Errorf("NameSilo 更新失败: %s", truncate(string(upd), 200))
	}
	return nil
}

func between(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	i += len(start)
	j := strings.Index(s[i:], end)
	if j < 0 {
		return ""
	}
	return strings.TrimSpace(s[i : i+j])
}

func updateWebhook(rec kvstore.DDNSRecord, ip string) error {	if rec.Webhook == "" {
		return errors.New("请填写 Webhook 地址")
	}
	url := strings.ReplaceAll(rec.Webhook, "{ip}", ip)
	url = strings.ReplaceAll(url, "{domain}", rec.Domain)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "QdPanel-DDNS")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("Webhook 返回 %d: %s", resp.StatusCode, truncate(string(body), 160))
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
