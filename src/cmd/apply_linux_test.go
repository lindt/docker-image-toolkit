//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyPrintsScratchStage(t *testing.T) {
	isolateExport(t)
	out := captureStdout(t, func() error {
		return runApply(nil, []string{"/bin/echo", "hello"})
	})
	want := "FROM scratch\nCOPY --from=development " + exportPath + " /\nENTRYPOINT [\"/bin/echo\"]\nCMD [\"hello\"]\n"
	if !strings.Contains(out, want) {
		t.Fatalf("output = %q", out)
	}
}

func TestApplyNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	err := runApply(nil, nil)
	if err == nil || !strings.Contains(err.Error(), "Pass the image command after --") {
		t.Fatalf("error = %v", err)
	}
}

func TestApplyRequiresImageAndTag(t *testing.T) {
	isolateExport(t)
	applyTag = "hello-min"
	err := runApply(nil, []string{"/bin/echo", "hello"})
	if err == nil || !strings.Contains(err.Error(), "Pass --from") {
		t.Fatalf("error = %v", err)
	}
	applyTag = ""
	applyFrom = "alpine:3.25"
	err = runApply(nil, []string{"/bin/echo", "hello"})
	if err == nil || !strings.Contains(err.Error(), "Pass --tag") {
		t.Fatalf("error = %v", err)
	}
}

func TestFinishDockerfiles(t *testing.T) {
	dev := developmentDockerfile("alpine:3.25", []string{"/docker-image-toolkit", "export", "--path=/export", "--", "echo", "hello"}, "")
	if !strings.Contains(dev, "FROM alpine:3.25\n") || !strings.Contains(dev, "ENV DOCKER_IMAGE_TOOLKIT_REPORT=1\n") || !strings.Contains(dev, `RUN ["/docker-image-toolkit", "export", "--path=/export", "--", "echo", "hello"]`) {
		t.Fatalf("development = %q", dev)
	}
	withUser := developmentDockerfile("alpine:3.25", []string{"export"}, "65534:65534")
	if !strings.Contains(withUser, "ENV DOCKER_IMAGE_TOOLKIT_USER=65534:65534\n") {
		t.Fatalf("development user = %q", withUser)
	}
	scratch := scratchImageDockerfile([]string{"/bin/echo", "hello"}, []string{"/run"}, "")
	want := "FROM scratch\nCOPY root /\nENTRYPOINT [\"/bin/echo\"]\nCMD [\"hello\"]\nVOLUME [\"/run\"]\n"
	if scratch != want {
		t.Fatalf("scratch = %q", scratch)
	}
	owned := scratchImageDockerfile([]string{"/bin/echo"}, nil, "65534:65534")
	wantOwned := "FROM scratch\nCOPY --chown=65534:65534 root /\nENTRYPOINT [\"/bin/echo\"]\nUSER 65534:65534\n"
	if owned != wantOwned {
		t.Fatalf("owned = %q", owned)
	}
}

func TestLocalizeSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "busybox"), []byte("box"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/bin/busybox", filepath.Join(root, "bin", "echo")); err != nil {
		t.Fatal(err)
	}
	if err := localizeSymlinks(root); err != nil {
		t.Fatal(err)
	}
	got, err := os.Readlink(filepath.Join(root, "bin", "echo"))
	if err != nil || got != "busybox" {
		t.Fatalf("link = %q %v", got, err)
	}
	tarPath, err := tarDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tarPath)
	file, err := os.Open(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	tr := tar.NewReader(file)
	var link string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if hdr.Name == "bin/echo" {
			link = hdr.Linkname
		}
	}
	if link != "busybox" {
		t.Fatalf("archived link = %q", link)
	}
}

func TestVolumesFromLog(t *testing.T) {
	got := volumesFromLog("Step 1\nvolumes:\n/run\n/var/log/nginx\nSuccessfully built\n")
	if strings.Join(got, "\n") != "/run\n/var/log/nginx" {
		t.Fatalf("volumes = %v", got)
	}
	prefixed := "#8 0.5 volumes:\n#8 0.5 /run\n#8 0.6 not copied:\n#8 0.6 /etc/ssl\n"
	if strings.Join(volumesFromLog(prefixed), "\n") != "/run" {
		t.Fatalf("volumes = %v", volumesFromLog(prefixed))
	}
	if strings.Join(omissionsFromLog(prefixed), "\n") != "/etc/ssl" {
		t.Fatalf("omissions = %v", omissionsFromLog(prefixed))
	}
}

func TestRunInvocationListsVolumes(t *testing.T) {
	got := runInvocation("app:min", []string{"/run", "/var/log"}, "")
	want := "docker run --rm --mount type=tmpfs,destination=/run --mount type=tmpfs,destination=/var/log app:min"
	if got != want {
		t.Fatalf("command = %q", got)
	}
	asUser := runInvocation("app:min", nil, "65534:65534")
	wantUser := "docker run --rm --user 65534:65534 --cap-drop=ALL --security-opt no-new-privileges app:min"
	if asUser != wantUser {
		t.Fatalf("command = %q", asUser)
	}
}

func TestNotesFromLog(t *testing.T) {
	log := "#8 0.5 volumes:\n#8 0.5 /run\n#8 0.6 port 80 is below 1024. Use a higher port, or add --cap-add NET_BIND_SERVICE to the run command.\n#8 0.6 setuid file /opt/app/helper is still in the image. The run command keeps it from changing user.\n"
	got := notesFromLog(log)
	want := "port 80 is below 1024. Use a higher port, or add --cap-add NET_BIND_SERVICE to the run command.\nsetuid file /opt/app/helper is still in the image. The run command keeps it from changing user.\n"
	if got != want {
		t.Fatalf("notes = %q", got)
	}
}

func TestNormalizeUser(t *testing.T) {
	got, err := normalizeUser("65534:65534")
	if err != nil || got != "65534:65534" {
		t.Fatalf("user = %q %v", got, err)
	}
	got, err = normalizeUser("65534")
	if err != nil || got != "65534" {
		t.Fatalf("user = %q %v", got, err)
	}
	if _, err := normalizeUser("nobody"); err == nil || !strings.Contains(err.Error(), "numeric id") {
		t.Fatalf("error = %v", err)
	}
}

func TestScratchStageIncludesVolumes(t *testing.T) {
	got := scratchStage([]string{"/usr/sbin/nginx", "-g", "daemon off;"}, "/export", []string{"/run", "/var/log/nginx"}, "")
	want := `FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/usr/sbin/nginx"]
CMD ["-g", "daemon off;"]
VOLUME ["/run", "/var/log/nginx"]
`
	if got != want {
		t.Fatalf("stage = %q", got)
	}
}
