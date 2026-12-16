package inject

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/akeyless-community/akeyless-container-injector/internal/akeyless"
	"github.com/akeyless-community/akeyless-container-injector/internal/config"
)

type Result struct {
	Env         map[string]string
	Fingerprints map[string]string // secret path -> fingerprint
}

func Apply(spec config.Spec, materials map[string]akeyless.Material) (Result, error) {
	res := Result{
		Env:          make(map[string]string),
		Fingerprints: make(map[string]string),
	}
	// secret_dir is created lazily by writeSecretFile, so env-only specs never need it.
	for _, target := range spec.Secrets {
		path := normalizePath(target.Path)
		mat, ok := materials[path]
		if !ok {
			return Result{}, fmt.Errorf("missing material for %q", path)
		}
		res.Fingerprints[path] = mat.Fingerprint
		if target.Env != "" {
			if target.Type == config.TypeCertificate && mat.CertPEM != "" {
				res.Env[target.Env] = mat.CertPEM
			} else {
				res.Env[target.Env] = mat.Value
			}
		}
		if target.KeyEnv != "" && mat.KeyPEM != "" {
			res.Env[target.KeyEnv] = mat.KeyPEM
		}
		if target.File != "" {
			content := mat.Value
			if target.Type == config.TypeCertificate && mat.CertPEM != "" {
				content = mat.CertPEM
			}
			dest := filepath.Join(spec.SecretDir, filepath.Base(target.File))
			if err := writeSecretFile(dest, content); err != nil {
				return Result{}, err
			}
		}
		if target.KeyFile != "" && mat.KeyPEM != "" {
			dest := filepath.Join(spec.SecretDir, filepath.Base(target.KeyFile))
			if err := writeSecretFile(dest, mat.KeyPEM); err != nil {
				return Result{}, err
			}
		}
	}
	return res, nil
}

func SetProcessEnv(env map[string]string) {
	for k, v := range env {
		_ = os.Setenv(k, v)
	}
}

// writeSecretFile writes value atomically with mode 0600. The temporary file is created
// with O_EXCL under a random name, so another user who can write to secret_dir cannot
// pre-create it (or plant a symlink) to receive the secret; it is removed on any failure.
func writeSecretFile(path, value string) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	warnIfShared(dir)
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
		}
	}()
	if err = f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err = f.WriteString(value); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

var warnedDirs sync.Map

// warnIfShared logs once per directory when secret_dir is writable by group or others.
func warnIfShared(dir string) {
	if runtime.GOOS == "windows" {
		return
	}
	fi, err := os.Stat(dir)
	if err != nil || fi.Mode().Perm()&0o022 == 0 {
		return
	}
	if _, done := warnedDirs.LoadOrStore(dir, true); !done {
		log.Printf("warning: secret_dir %s is writable by other users (mode %o); use a private directory", dir, fi.Mode().Perm())
	}
}

func normalizePath(p string) string {
	p = strings.TrimSpace(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}
