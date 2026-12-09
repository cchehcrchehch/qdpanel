package api

import (
	"errors"
	"io"
	"net/http"
	"os"
	"os/user"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type fileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_time"`
	Mode    string `json:"mode"`
	Owner   string `json:"owner"`
}

var protectedPrefix = []string{"/proc", "/sys", "/dev", "/boot"}

func cleanFilePath(p string) string {
	if strings.TrimSpace(p) == "" {
		return "/"
	}
	return path.Clean("/" + strings.TrimSpace(p))
}

func isProtectedPath(p string) bool {
	for _, prefix := range protectedPrefix {
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			return true
		}
	}
	return false
}

func (a *App) handleFilesList(w http.ResponseWriter, r *http.Request) {
	target := cleanFilePath(r.URL.Query().Get("path"))
	info, err := os.Stat(target)
	if err != nil {
		fail(w, http.StatusNotFound, "路径不存在")
		return
	}
	if !info.IsDir() {
		fail(w, http.StatusBadRequest, "不是目录")
		return
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		fail(w, http.StatusForbidden, "无法读取目录: "+err.Error())
		return
	}
	list := make([]fileEntry, 0, len(entries))
	for _, e := range entries {
		full := filepath.Join(target, e.Name())
		item := fileEntry{Name: e.Name(), Path: full, IsDir: e.IsDir()}
		if fi, err := e.Info(); err == nil {
			item.Size = fi.Size()
			item.ModTime = fi.ModTime().Unix()
			item.Mode = fi.Mode().String()
			item.Owner = fileOwner(full)
		}
		list = append(list, item)
	}
	// 目录在前，按名称排序
	sortFileEntries(list)
	parent := path.Dir(target)
	if parent == "." {
		parent = "/"
	}
	ok(w, map[string]any{
		"path":    target,
		"parent":  parent,
		"entries": list,
		"writable": !isProtectedPath(target),
	})
}

func sortFileEntries(list []fileEntry) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0; j-- {
			a, b := list[j-1], list[j]
			swap := false
			if a.IsDir != b.IsDir {
				swap = !a.IsDir && b.IsDir
			} else {
				swap = strings.ToLower(a.Name) > strings.ToLower(b.Name)
			}
			if !swap {
				break
			}
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
}

func (a *App) handleFilesDownload(w http.ResponseWriter, r *http.Request) {
	target := cleanFilePath(r.URL.Query().Get("path"))
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		fail(w, http.StatusBadRequest, "文件不存在")
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(target)+"\"")
	http.ServeFile(w, r, target)
}

func (a *App) handleFilesUpload(w http.ResponseWriter, r *http.Request) {
	dir := cleanFilePath(r.URL.Query().Get("path"))
	if isProtectedPath(dir) {
		fail(w, http.StatusForbidden, "该目录不允许写入")
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		fail(w, http.StatusBadRequest, "上传解析失败")
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		fail(w, http.StatusBadRequest, "没有文件")
		return
	}
	names := make([]string, 0, len(files))
	for _, header := range files {
		src, err := header.Open()
		if err != nil {
			fail(w, http.StatusBadRequest, "读取上传文件失败")
			return
		}
		name := filepath.Base(header.Filename)
		dst, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			src.Close()
			fail(w, http.StatusForbidden, "写入失败: "+err.Error())
			return
		}
		_, copyErr := io.Copy(dst, src)
		src.Close()
		dst.Close()
		if copyErr != nil {
			fail(w, http.StatusInternalServerError, "写入失败")
			return
		}
		names = append(names, name)
	}
	ok(w, map[string]any{"uploaded": names})
}

// handleFilesTouch 新建空文件
func (a *App) handleFilesTouch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	target := cleanFilePath(req.Path)
	if isProtectedPath(target) {
		fail(w, http.StatusForbidden, "该目录不允许写入")
		return
	}
	if _, err := os.Stat(target); err == nil {
		fail(w, http.StatusBadRequest, "同名文件已存在")
		return
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		fail(w, http.StatusBadRequest, "创建失败: "+err.Error())
		return
	}
	f.Close()
	ok(w, map[string]any{"path": target})
}

func (a *App) handleFilesMkdir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	target := cleanFilePath(req.Path)
	if isProtectedPath(target) {
		fail(w, http.StatusForbidden, "该目录不允许写入")
		return
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		fail(w, http.StatusBadRequest, "创建失败: "+err.Error())
		return
	}
	ok(w, map[string]any{"path": target})
}

func (a *App) handleFilesRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		NewName string `json:"new_name"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	src := cleanFilePath(req.Path)
	if isProtectedPath(src) {
		fail(w, http.StatusForbidden, "该路径不允许修改")
		return
	}
	name := strings.TrimSpace(req.NewName)
	if name == "" || strings.ContainsAny(name, "/\\") {
		fail(w, http.StatusBadRequest, "名称不合法")
		return
	}
	dst := filepath.Join(filepath.Dir(src), name)
	if err := os.Rename(src, dst); err != nil {
		fail(w, http.StatusBadRequest, "重命名失败: "+err.Error())
		return
	}
	ok(w, map[string]any{"path": dst})
}

func (a *App) handleFilesDelete(w http.ResponseWriter, r *http.Request) {
	target := cleanFilePath(r.URL.Query().Get("path"))
	if target == "/" {
		fail(w, http.StatusBadRequest, "不能删除根目录")
		return
	}
	if isProtectedPath(target) {
		fail(w, http.StatusForbidden, "该路径不允许删除")
		return
	}
	if err := os.RemoveAll(target); err != nil {
		fail(w, http.StatusBadRequest, "删除失败: "+err.Error())
		return
	}
	ok(w, nil)
}

var errNoSuchFile = errors.New("文件不存在")

// fileOwner 返回 uid:gid（能解析用户名时用名称）
func fileOwner(p string) string {
	info, err := os.Lstat(p)
	if err != nil {
		return "-"
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "-"
	}
	uid := strconv.FormatUint(uint64(st.Uid), 10)
	gid := strconv.FormatUint(uint64(st.Gid), 10)
	if u, err := user.LookupId(uid); err == nil {
		uid = u.Username
	}
	if g, err := user.LookupGroupId(gid); err == nil {
		gid = g.Name
	}
	return uid + ":" + gid
}

// 预留：读取文本文件内容（未在路由中启用）
func readTextFile(p string, limit int64) (string, error) {
	info, err := os.Stat(p)
	if err != nil {
		return "", errNoSuchFile
	}
	if info.IsDir() {
		return "", errors.New("是目录")
	}
	if info.Size() > limit {
		return "", errors.New("文件过大")
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
