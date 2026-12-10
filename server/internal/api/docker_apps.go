package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"qdpanel/internal/dockerx"
	"qdpanel/internal/procutil"
)

type dockerApp struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Desc     string   `json:"desc"`
	Category string   `json:"category"`
	Image    string   `json:"image"`
	Ports    []string `json:"ports"`
	Volumes  []string `json:"volumes"`
	Env      []string `json:"env"`
	Command  string   `json:"command,omitempty"`
}

// dockerApps 内置常用容器应用模板（默认端口，部署时可覆盖）
func dockerApps() []dockerApp {
	return []dockerApp{
		{Key: "nginx", Name: "Nginx", Desc: "高性能 Web 服务器与反向代理", Category: "web", Image: "nginx:1.27-alpine", Ports: []string{"80:80"}},
		{Key: "caddy", Name: "Caddy", Desc: "自动 HTTPS 的 Web 服务器", Category: "web", Image: "caddy:2-alpine", Ports: []string{"80:80", "443:443"}, Volumes: []string{"./data:/data", "./config:/config"}},
		{Key: "mysql", Name: "MySQL", Desc: "关系型数据库 8.0", Category: "database", Image: "mysql:8.0", Ports: []string{"3306:3306"}, Volumes: []string{"./data:/var/lib/mysql"}, Env: []string{"MYSQL_ROOT_PASSWORD=qdpanel"}},
		{Key: "postgres", Name: "PostgreSQL", Desc: "关系型数据库 16", Category: "database", Image: "postgres:16-alpine", Ports: []string{"5432:5432"}, Volumes: []string{"./data:/var/lib/postgresql/data"}, Env: []string{"POSTGRES_PASSWORD=qdpanel"}},
		{Key: "redis", Name: "Redis", Desc: "内存缓存与数据结构服务", Category: "database", Image: "redis:7-alpine", Ports: []string{"6379:6379"}, Volumes: []string{"./data:/data"}},
		{Key: "mongo", Name: "MongoDB", Desc: "文档数据库 7", Category: "database", Image: "mongo:7", Ports: []string{"27017:27017"}, Volumes: []string{"./data:/data/db"}},
		{Key: "minio", Name: "MinIO", Desc: "S3 兼容对象存储", Category: "storage", Image: "minio/minio:latest", Ports: []string{"9000:9000", "9001:9001"}, Volumes: []string{"./data:/data"}, Env: []string{"MINIO_ROOT_USER=admin", "MINIO_ROOT_PASSWORD=qdpanel123"}, Command: "server /data --console-address \":9001\""},
		{Key: "gitea", Name: "Gitea", Desc: "自托管 Git 服务", Category: "dev", Image: "gitea/gitea:1", Ports: []string{"3000:3000", "2222:22"}, Volumes: []string{"./data:/data"}},
		{Key: "portainer", Name: "Portainer", Desc: "Docker 可视化管理", Category: "dev", Image: "portainer/portainer-ce:latest", Ports: []string{"9443:9443"}, Volumes: []string{"/var/run/docker.sock:/var/run/docker.sock", "./data:/data"}},
		{Key: "wordpress", Name: "WordPress", Desc: "博客与建站系统（含 MySQL）", Category: "web", Image: "wordpress:6", Ports: []string{"8080:80"}, Volumes: []string{"./data:/var/www/html"}, Env: []string{"WORDPRESS_DB_HOST=db:3306", "WORDPRESS_DB_PASSWORD=qdpanel"}},
		{Key: "rabbitmq", Name: "RabbitMQ", Desc: "消息队列（含管理台）", Category: "dev", Image: "rabbitmq:3-management-alpine", Ports: []string{"5672:5672", "15672:15672"}, Volumes: []string{"./data:/var/lib/rabbitmq"}},
		{Key: "uptime-kuma", Name: "Uptime Kuma", Desc: "站点可用性监控", Category: "monitor", Image: "louislam/uptime-kuma:1", Ports: []string{"3001:3001"}, Volumes: []string{"./data:/app/data"}},
	}
}

func findDockerApp(key string) (dockerApp, bool) {
	for _, a := range dockerApps() {
		if a.Key == key {
			return a, true
		}
	}
	return dockerApp{}, false
}

func renderCompose(app dockerApp, name string, ports []string, extraEnv []string) string {
	env := append([]string{}, app.Env...)
	env = append(env, extraEnv...)

	var b strings.Builder
	b.WriteString("services:\n")
	b.WriteString("  " + name + ":\n")
	b.WriteString("    image: " + app.Image + "\n")
	b.WriteString("    container_name: " + name + "\n")
	b.WriteString("    restart: unless-stopped\n")
	if len(ports) > 0 {
		b.WriteString("    ports:\n")
		for _, p := range ports {
			b.WriteString("      - \"" + p + "\"\n")
		}
	}
	if len(app.Volumes) > 0 {
		b.WriteString("    volumes:\n")
		for _, v := range app.Volumes {
			b.WriteString("      - " + v + "\n")
		}
	}
	if len(env) > 0 {
		b.WriteString("    environment:\n")
		for _, e := range env {
			b.WriteString("      - " + e + "\n")
		}
	}
	if app.Command != "" {
		b.WriteString("    command: " + app.Command + "\n")
	}
	return b.String()
}

// composeStatus 返回项目内运行数与总数
func composeStatus(project string) (running int, total int) {
	out, err := procutil.Run(15*time.Second, "docker", "ps", "-a",
		"--filter", "label=com.docker.compose.project="+project,
		"--format", "{{.State}}")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		total++
		if line == "running" {
			running++
		}
	}
	return running, total
}

// handleDockerApps 返回模板与是否已部署
func (a *App) handleDockerApps(w http.ResponseWriter, r *http.Request) {
	type item struct {
		dockerApp
		Deployed bool   `json:"deployed"`
		Running  int    `json:"running"`
		Total    int    `json:"total"`
		Dir      string `json:"dir,omitempty"`
	}
	list := make([]item, 0, len(dockerApps()))
	for _, app := range dockerApps() {
		dir := filepath.Join(a.cfg.DataDir, "docker-apps", app.Key)
		_, err := os.Stat(filepath.Join(dir, "docker-compose.yml"))
		deployed := err == nil
		running, total := 0, 0
		if deployed && dockerx.Available() {
			running, total = composeStatus(app.Key)
		}
		list = append(list, item{dockerApp: app, Deployed: deployed, Running: running, Total: total, Dir: dir})
	}
	ok(w, map[string]any{"items": list, "docker_ready": dockerx.Available()})
}

// handleDockerAppDeploy 生成 compose 并启动
func (a *App) handleDockerAppDeploy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key   string   `json:"key"`
		Name  string   `json:"name"`
		Ports []string `json:"ports"`
		Env   []string `json:"env"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !dockerx.Available() {
		fail(w, http.StatusBadRequest, "未检测到可用的 Docker，请先在应用市场安装并启动 Docker")
		return
	}
	app, found := findDockerApp(req.Key)
	if !found {
		fail(w, http.StatusNotFound, "应用不存在")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = app.Key
	}
	if !safeName(name) {
		fail(w, http.StatusBadRequest, "名称只能包含字母、数字、中划线与下划线")
		return
	}
	ports := req.Ports
	if len(ports) == 0 {
		ports = app.Ports
	}

	dir := filepath.Join(a.cfg.DataDir, "docker-apps", app.Key)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(w, http.StatusInternalServerError, "创建目录失败")
		return
	}
	composePath := filepath.Join(dir, "docker-compose.yml")
	if err := os.WriteFile(composePath, []byte(renderCompose(app, name, ports, req.Env)), 0o644); err != nil {
		fail(w, http.StatusInternalServerError, "写入 compose 失败")
		return
	}
	out, err := procutil.Run(300*time.Second, "docker", "compose", "-f", composePath, "up", "-d")
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg == "" {
			msg = "docker compose 执行失败（可能拉取镜像超时或端口被占用）"
		}
		fail(w, http.StatusBadGateway, "部署失败："+msg)
		return
	}
	running, total := composeStatus(app.Key)
	ok(w, map[string]any{
		"key": app.Key, "name": name, "dir": dir,
		"output": strings.TrimSpace(out), "running": running, "total": total,
	})
}

// handleDockerAppRemove 停止并删除部署目录中的容器
func (a *App) handleDockerAppRemove(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if _, found := findDockerApp(key); !found {
		fail(w, http.StatusNotFound, "应用不存在")
		return
	}
	dir := filepath.Join(a.cfg.DataDir, "docker-apps", key)
	composePath := filepath.Join(dir, "docker-compose.yml")
	if _, err := os.Stat(composePath); err != nil {
		fail(w, http.StatusBadRequest, "该应用尚未部署")
		return
	}
	out, err := procutil.Run(120*time.Second, "docker", "compose", "-f", composePath, "down", "--remove-orphans")
	if err != nil {
		fail(w, http.StatusBadGateway, "停止失败："+strings.TrimSpace(out))
		return
	}
	ok(w, map[string]any{"output": strings.TrimSpace(out)})
}

func safeName(s string) bool {
	if s == "" || len(s) > 40 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
