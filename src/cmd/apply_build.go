//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"archive/tar"
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// finishImage traces the command inside the source image and tags a scratch
// image that contains only the files that trace copied.
func finishImage(from, tag string, command []string) error {
	builder, err := findBuilder()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(os.TempDir(), 0o755); err != nil {
		return fmt.Errorf("cannot create a work directory: %s. Pass --tag on a machine with a writable temp directory", err)
	}
	work, err := os.MkdirTemp("", "docker-image-toolkit-apply-")
	if err != nil {
		return fmt.Errorf("cannot create a work directory: %s. Pass --tag on a machine with a writable temp directory", err)
	}
	defer os.RemoveAll(work)

	bin := filepath.Join(work, "docker-image-toolkit")
	if err := copyExecutable(bin); err != nil {
		return err
	}
	run := exportRunArgs(command)
	devFile := filepath.Join(work, "Dockerfile")
	if err := os.WriteFile(devFile, []byte(developmentDockerfile(from, run, imageUser)), 0o644); err != nil {
		return err
	}

	srcTag := "docker-image-toolkit-build-" + randomID()
	logOut, err := builder.build(work, srcTag)
	if err != nil {
		return err
	}
	defer builder.removeImage(srcTag)

	exportDir := filepath.Join(work, "root")
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		return err
	}
	if err := builder.copyExport(srcTag, exportDir); err != nil {
		return err
	}
	if err := localizeSymlinks(exportDir); err != nil {
		return err
	}
	imageDir := filepath.Join(work, "image")
	if err := os.MkdirAll(imageDir, 0o755); err != nil {
		return err
	}
	if err := os.Rename(exportDir, filepath.Join(imageDir, "root")); err != nil {
		return err
	}
	scratch := scratchImageDockerfile(command, volumesFromLog(logOut), imageUser)
	if err := os.WriteFile(filepath.Join(imageDir, "Dockerfile"), []byte(scratch), 0o644); err != nil {
		return err
	}
	if _, err := builder.build(imageDir, tag); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "wrote %s\n", tag)
	fmt.Fprintln(os.Stdout, runInvocation(tag, volumesFromLog(logOut), imageUser))
	fmt.Fprint(os.Stdout, formatOmissions(omissionsFromLog(logOut)))
	fmt.Fprint(os.Stdout, notesFromLog(logOut))
	return nil
}

func runInvocation(tag string, volumes []string, user string) string {
	var b strings.Builder
	b.WriteString("docker run --rm")
	if user != "" {
		b.WriteString(" --user ")
		b.WriteString(user)
		b.WriteString(" --cap-drop=ALL --security-opt no-new-privileges")
	}
	for _, volume := range volumes {
		b.WriteString(" --mount type=tmpfs,destination=")
		b.WriteString(volume)
	}
	b.WriteString(" ")
	b.WriteString(tag)
	return b.String()
}

func exportRunArgs(command []string) []string {
	args := []string{"/docker-image-toolkit", "export", "--path=/export"}
	for _, bin := range binaries {
		args = append(args, "--binary", bin)
	}
	for _, config := range configs {
		args = append(args, "--config", config)
	}
	for _, probe := range probes {
		args = append(args, "--probe", probe)
	}
	if includeRuntime {
		args = append(args, "--runtime")
	}
	if verbose {
		args = append(args, "--verbose")
	}
	args = append(args, "--")
	args = append(args, command...)
	return args
}

func developmentDockerfile(base string, run []string, user string) string {
	var b strings.Builder
	b.WriteString("FROM " + base + "\n")
	b.WriteString("COPY docker-image-toolkit /docker-image-toolkit\n")
	b.WriteString("ENV " + reportOmissionsEnv + "=1\n")
	if user != "" {
		b.WriteString("ENV " + imageUserEnv + "=" + user + "\n")
	}
	b.WriteString("RUN " + jsonArgs(run) + "\n")
	return b.String()
}

func scratchImageDockerfile(command, volumes []string, user string) string {
	var b strings.Builder
	b.WriteString("FROM scratch\n")
	if user == "" {
		b.WriteString("COPY root /\n")
	} else {
		b.WriteString("COPY --chown=" + user + " root /\n")
	}
	if len(command) > 0 {
		b.WriteString("ENTRYPOINT [" + strconvQuote(command[0]) + "]\n")
	}
	if len(command) > 1 {
		b.WriteString("CMD " + jsonArgs(command[1:]) + "\n")
	}
	if len(volumes) > 0 {
		b.WriteString("VOLUME " + jsonArgs(volumes) + "\n")
	}
	if user != "" {
		b.WriteString("USER " + user + "\n")
	}
	return b.String()
}

func notesFromLog(log string) string {
	var b strings.Builder
	for _, line := range strings.Split(log, "\n") {
		line = plainLogLine(line)
		if strings.HasPrefix(line, "port ") || strings.HasPrefix(line, "setuid file ") || strings.HasPrefix(line, "setgid file ") {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func jsonArgs(args []string) string {
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = strconvQuote(arg)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func strconvQuote(s string) string {
	return strings.ReplaceAll(fmt.Sprintf("%q", s), "\n", "")
}

func volumesFromLog(log string) []string {
	return sectionFromLog(log, "volumes:")
}

func omissionsFromLog(log string) []string {
	return sectionFromLog(log, "not copied:")
}

func sectionFromLog(log, header string) []string {
	var out []string
	seen := false
	for _, line := range strings.Split(log, "\n") {
		line = plainLogLine(line)
		if line == header {
			seen = true
			continue
		}
		if !seen {
			continue
		}
		if strings.HasPrefix(line, "/") {
			out = append(out, line)
			continue
		}
		if line == "" {
			continue
		}
		break
	}
	return out
}

// plainLogLine drops a BuildKit prefix such as "#12 0.341 ".
func plainLogLine(line string) string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "#") {
		return line
	}
	rest := strings.TrimSpace(strings.TrimLeft(line, "#0123456789"))
	time, message, ok := strings.Cut(rest, " ")
	if !ok || !strings.Contains(time, ".") {
		return line
	}
	return strings.TrimSpace(message)
}

func copyExecutable(dest string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot read the toolkit binary: %s", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	in, err := os.Open(exe)
	if err != nil {
		return fmt.Errorf("cannot read the toolkit binary: %s", err)
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return os.Chmod(dest, 0o755)
}

func randomID() string {
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

type imageBuilder interface {
	build(dir, tag string) (string, error)
	copyExport(image, dest string) error
	removeImage(tag string) error
}

func findBuilder() (imageBuilder, error) {
	for _, name := range []string{"docker", "podman", "nerdctl", "buildah"} {
		if path, err := exec.LookPath(name); err == nil {
			return &cliBuilder{name: name, path: path}, nil
		}
	}
	if sock := dockerSocket(); sock != "" {
		return &socketBuilder{path: sock}, nil
	}
	return nil, fmt.Errorf("no container builder found. Mount /var/run/docker.sock, or install docker, podman, nerdctl, or buildah")
}

func dockerSocket() string {
	if host := os.Getenv("DOCKER_HOST"); strings.HasPrefix(host, "unix://") {
		candidate := strings.TrimPrefix(host, "unix://")
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	candidates := []string{"/var/run/docker.sock", "/run/docker.sock", "/run/podman/podman.sock", "/var/run/podman/podman.sock"}
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		candidates = append(candidates, filepath.Join(dir, "podman", "podman.sock"))
	}
	for _, candidate := range candidates {
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	return ""
}

type cliBuilder struct {
	name string
	path string
}

func (b *cliBuilder) build(dir, tag string) (string, error) {
	args := []string{"build", "-t", tag, dir}
	if b.name == "buildah" {
		args = []string{"bud", "-t", tag, dir}
	}
	cmd := exec.Command(b.path, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return buf.String(), fmt.Errorf("builder failed: %s\n%s", err, tail(buf.String()))
	}
	return buf.String(), nil
}

func (b *cliBuilder) copyExport(image, dest string) error {
	name := "dit-apply-" + randomID()
	create := exec.Command(b.path, "create", "--name", name, image)
	if out, err := create.CombinedOutput(); err != nil {
		return fmt.Errorf("cannot read the minimized files: %s\n%s", err, tail(string(out)))
	}
	defer exec.Command(b.path, "rm", "-f", name).Run()
	copy := exec.Command(b.path, "cp", name+":/export/.", dest)
	if out, err := copy.CombinedOutput(); err != nil {
		return fmt.Errorf("cannot read the minimized files: %s\n%s", err, tail(string(out)))
	}
	return nil
}

func (b *cliBuilder) removeImage(tag string) error {
	return exec.Command(b.path, "rmi", "-f", tag).Run()
}

type socketBuilder struct {
	path    string
	version string
}

func (b *socketBuilder) apiVersion() string {
	if b.version != "" {
		return b.version
	}
	resp, err := b.do(http.MethodGet, "/version", "", nil, 0)
	if err != nil {
		b.version = "v1.41"
		return b.version
	}
	defer resp.Body.Close()
	var info struct {
		ApiVersion string
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil || info.ApiVersion == "" {
		b.version = "v1.41"
		return b.version
	}
	b.version = "v" + info.ApiVersion
	return b.version
}

func (b *socketBuilder) do(method, path, contentType string, body io.Reader, length int64) (*http.Response, error) {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", b.path)
		},
	}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Minute}
	req, err := http.NewRequest(method, "http://docker"+path, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = length
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
	}
	return client.Do(req)
}

func (b *socketBuilder) build(dir, tag string) (string, error) {
	tarPath, err := tarDirectory(dir)
	if err != nil {
		return "", err
	}
	defer os.Remove(tarPath)
	file, err := os.Open(tarPath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	query := url.Values{}
	query.Set("t", tag)
	query.Set("dockerfile", "Dockerfile")
	query.Set("rm", "1")
	path := "/" + b.apiVersion() + "/build?" + query.Encode()
	resp, err := b.do(http.MethodPost, path, "application/x-tar", file, info.Size())
	if err != nil {
		return "", fmt.Errorf("builder failed: %s. Mount /var/run/docker.sock, or install docker, podman, nerdctl, or buildah", err)
	}
	defer resp.Body.Close()
	logOut, buildErr := readBuildStream(resp.Body)
	if resp.StatusCode >= 300 && buildErr == nil {
		buildErr = fmt.Errorf("builder returned %s", resp.Status)
	}
	if buildErr != nil {
		return logOut, fmt.Errorf("builder failed: %s\n%s", buildErr, tail(logOut))
	}
	return logOut, nil
}

func (b *socketBuilder) copyExport(image, dest string) error {
	payload, _ := json.Marshal(map[string]any{"Image": image, "Cmd": []string{"/bin/true"}})
	resp, err := b.do(http.MethodPost, "/"+b.apiVersion()+"/containers/create", "application/json", bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return fmt.Errorf("cannot read the minimized files: %s", err)
	}
	defer resp.Body.Close()
	var created struct {
		Id      string
		ID      string
		Message string
	}
	_ = json.NewDecoder(resp.Body).Decode(&created)
	id := created.Id
	if id == "" {
		id = created.ID
	}
	if resp.StatusCode >= 300 || id == "" {
		return fmt.Errorf("cannot read the minimized files: %s", resp.Status)
	}
	defer b.discard(http.MethodDelete, "/"+b.apiVersion()+"/containers/"+id+"?force=1")

	archive, err := b.do(http.MethodGet, "/"+b.apiVersion()+"/containers/"+id+"/archive?path="+url.QueryEscape("/export"), "", nil, 0)
	if err != nil {
		return fmt.Errorf("cannot read the minimized files: %s", err)
	}
	defer archive.Body.Close()
	if archive.StatusCode >= 300 {
		return fmt.Errorf("cannot read the minimized files: %s", archive.Status)
	}
	return unpackExport(archive.Body, dest)
}

func (b *socketBuilder) removeImage(tag string) error {
	resp, err := b.do(http.MethodDelete, "/"+b.apiVersion()+"/images/"+url.PathEscape(tag)+"?force=1", "", nil, 0)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (b *socketBuilder) discard(method, path string) {
	resp, err := b.do(method, path, "", nil, 0)
	if err != nil || resp == nil {
		return
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
}

func readBuildStream(r io.Reader) (string, error) {
	var text strings.Builder
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	var buildErr error
	for scanner.Scan() {
		line := scanner.Bytes()
		var msg struct {
			Stream string
			Error  string
		}
		if err := json.Unmarshal(line, &msg); err != nil {
			text.Write(line)
			text.WriteByte('\n')
			continue
		}
		text.WriteString(msg.Stream)
		if msg.Error != "" {
			buildErr = fmt.Errorf("%s", strings.TrimSpace(msg.Error))
		}
	}
	if err := scanner.Err(); err != nil && buildErr == nil {
		buildErr = err
	}
	return text.String(), buildErr
}

func tarDirectory(dir string) (string, error) {
	file, err := os.CreateTemp("", "docker-image-toolkit-context-")
	if err != nil {
		return "", err
	}
	tw := tar.NewWriter(file)
	err = filepath.Walk(dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || path == dir {
			return walkErr
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if info.IsDir() {
			hdr.Name += "/"
			return tw.WriteHeader(hdr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			hdr.Typeflag = tar.TypeSymlink
			hdr.Linkname = target
			hdr.Size = 0
			return tw.WriteHeader(hdr)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(tw, in)
		return err
	})
	if err == nil {
		err = tw.Close()
	}
	if err == nil {
		err = file.Close()
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func unpackExport(r io.Reader, dest string) error {
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(hdr.Name)
		if name == "." || name == "export" {
			continue
		}
		name = strings.TrimPrefix(name, "export/")
		target := filepath.Join(dest, name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)&0o777)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(hdr.Linkname, target); err != nil {
				return err
			}
		case tar.TypeLink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			link := strings.TrimPrefix(filepath.Clean(hdr.Linkname), "export/")
			link = strings.TrimPrefix(link, "/")
			if err := os.Link(filepath.Join(dest, link), target); err != nil {
				return err
			}
		}
	}
}

// localizeSymlinks rewrites an absolute link to a relative one when the target
// was copied too. A scratch build drops a link that points outside the context.
func localizeSymlinks(root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			return err
		}
		target, err := os.Readlink(path)
		if err != nil || !filepath.IsAbs(target) {
			return err
		}
		local := filepath.Join(root, strings.TrimPrefix(filepath.Clean(target), "/"))
		if _, err := os.Stat(local); err != nil {
			return nil
		}
		rel, err := filepath.Rel(filepath.Dir(path), local)
		if err != nil {
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		return os.Symlink(rel, path)
	})
}

func tail(s string) string {
	if len(s) > 2000 {
		return s[len(s)-2000:]
	}
	return s
}
