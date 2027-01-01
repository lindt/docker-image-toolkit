//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"os"
	"path/filepath"
)

// runtimeFiles are the stores a later request reads without the first run
// opening them: the certificate bundle, the zone database, and the files
// glibc uses to resolve a name.
func runtimeFiles(root string) []string {
	var found []string
	candidates := []string{
		filepath.Join(root, "etc", "ssl", "certs"),
		filepath.Join(root, "etc", "ssl", "cert.pem"),
		filepath.Join(root, "etc", "pki", "tls", "certs", "ca-bundle.crt"),
		filepath.Join(root, "etc", "pki", "ca-trust", "extracted", "pem", "tls-ca-bundle.pem"),
		filepath.Join(root, "usr", "share", "zoneinfo"),
		filepath.Join(root, "etc", "localtime"),
		filepath.Join(root, "etc", "nsswitch.conf"),
		filepath.Join(root, "etc", "hosts"),
		filepath.Join(root, "etc", "resolv.conf"),
	}
	for _, candidate := range candidates {
		if _, err := os.Lstat(candidate); err == nil {
			found = append(found, candidate)
		}
	}
	return found
}

func runtimeLibraries(root string) []string {
	patterns := []string{
		filepath.Join(root, "lib", "libnss_dns.so.2"),
		filepath.Join(root, "lib", "libnss_files.so.2"),
		filepath.Join(root, "lib", "libresolv.so.2"),
		filepath.Join(root, "usr", "lib", "libnss_dns.so.2"),
		filepath.Join(root, "usr", "lib", "libnss_files.so.2"),
		filepath.Join(root, "usr", "lib", "libresolv.so.2"),
		filepath.Join(root, "lib", "*", "libnss_dns.so.2"),
		filepath.Join(root, "lib", "*", "libnss_files.so.2"),
		filepath.Join(root, "lib", "*", "libresolv.so.2"),
		filepath.Join(root, "usr", "lib", "*", "libnss_dns.so.2"),
		filepath.Join(root, "usr", "lib", "*", "libnss_files.so.2"),
		filepath.Join(root, "usr", "lib", "*", "libresolv.so.2"),
	}
	var found []string
	seen := map[string]struct{}{}
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, match := range matches {
			if _, ok := seen[match]; ok {
				continue
			}
			if _, err := os.Lstat(match); err != nil {
				continue
			}
			seen[match] = struct{}{}
			found = append(found, match)
		}
	}
	return found
}

func addRuntime() {
	for _, path := range runtimeFiles("/") {
		configs = append(configs, path)
	}
	for _, path := range runtimeLibraries("/") {
		if _, ok := seenBinaries[path]; ok {
			continue
		}
		seenBinaries[path] = struct{}{}
		binaries = append(binaries, path)
	}
}
