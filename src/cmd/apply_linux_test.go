//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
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

func TestScratchStageIncludesVolumes(t *testing.T) {
	got := scratchStage([]string{"/usr/sbin/nginx", "-g", "daemon off;"}, "/export", []string{"/run", "/var/log/nginx"})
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
