package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/caarlos0/env/v11"

	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// dataDirVariable is DataDir's variable, read before the others: the directory stands in for some of
// them (ADR 0378).
const dataDirVariable = "SPHERICON_DATA_DIR"

// keysDir and uploadsDir are the directories of the keys and of the uploaded pictures inside
// SPHERICON_DATA_DIR.
const (
	keysDir    = "keys"
	uploadsDir = "uploads"
)

// Key is one of the Instance's two own keys, as a line of an `.env` file names it.
type Key struct {
	Variable string
	Value    string
}

// keyFile is a variable a file of SPHERICON_DATA_DIR stands in for while it is empty (ADR 0376).
type keyFile struct {
	variable string
	name     string
	generate func() (string, error)
}

// keyFiles are the keys that have to be random and to stay the same, and nothing else: a setting
// is never read from a file (ADR 0172).
var keyFiles = []keyFile{
	{variable: "SPHERICON_ENCRYPTION_KEY", name: "encryption-key", generate: secrets.GenerateKeysetBase64},
	{variable: "SPHERICON_JWT_SECRET", name: "jwt-secret", generate: generateJWTSecret},
}

// generateJWTSecret is `openssl rand -hex 32`, what the reference tells an operator to run.
func generateJWTSecret() (string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	return hex.EncodeToString(secret), nil
}

// read is the key in the file of dir, empty when there is no such file.
func (f keyFile) read(dir string) (string, error) {
	path := filepath.Join(dir, f.name)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the key of %s: %w", f.variable, err)
	}
	key := strings.TrimSpace(string(raw))
	if key == "" {
		return "", fmt.Errorf("read the key of %s: %s is empty", f.variable, path)
	}
	return key, nil
}

// create makes the key and its file in dir, unless another process made the file first: its key
// stays. The key is written whole to a draft beside it, then linked, so no reader sees a part of one.
func (f keyFile) create(dir *os.Root) (err error) {
	key, err := f.generate()
	if err != nil {
		return err
	}
	draft := "." + f.name + "-" + rand.Text()
	file, err := dir.OpenFile(draft, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dir.Remove(draft)) }()
	_, writeErr := file.WriteString(key + "\n")
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	if err := dir.Link(draft, f.name); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

// environment is the process environment, completed from SPHERICON_DATA_DIR where a variable is unset
// or empty: the keys from their files, the storage of uploads, and the migrations at start, which one
// replica needs no separate step for. A value given in the environment wins.
func environment() (map[string]string, error) {
	vars := env.ToMap(os.Environ())
	data := vars[dataDirVariable]
	if data == "" {
		return vars, nil
	}
	dir, err := filepath.Abs(data)
	if err != nil {
		return vars, fmt.Errorf("read SPHERICON_DATA_DIR: %w", err)
	}
	complete := func(variable, value string) {
		if vars[variable] == "" && value != "" {
			vars[variable] = value
		}
	}
	complete("SPHERICON_DB_AUTO_MIGRATE", "true")
	complete("SPHERICON_BLOB_URL", uploadsURL(dir))
	for _, f := range keyFiles {
		if vars[f.variable] != "" {
			continue
		}
		key, err := f.read(filepath.Join(dir, keysDir))
		if err != nil {
			return vars, err
		}
		complete(f.variable, key)
	}
	return vars, nil
}

// uploadsURL is the SPHERICON_BLOB_URL of the uploads in dir. The directory is made with the first
// picture's storage, and temporary files are written beside the files: a rename from /tmp could
// cross devices.
func uploadsURL(dir string) string {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Join(dir, uploadsDir)), RawQuery: "create_dir=true&no_tmp_dir=true"}
	return u.String()
}

// parse reads the variables of T from environment.
func parse[T any]() (T, error) {
	var none T
	vars, err := environment()
	if err != nil {
		return none, err
	}
	parsed, err := env.ParseAsWithOptions[T](env.Options{Environment: vars})
	if err != nil {
		return none, fmt.Errorf("read the environment: %w", err)
	}
	return parsed, nil
}

// MissingKeys are the variables of the keys the server has to make before it starts: neither the
// environment nor a file of SPHERICON_DATA_DIR has them. There are none without that directory:
// Load then refuses, naming the variable.
func MissingKeys() ([]string, error) {
	vars, err := environment()
	if err != nil {
		return nil, err
	}
	if vars[dataDirVariable] == "" {
		return nil, nil
	}
	var missing []string
	for _, f := range keyFiles {
		if vars[f.variable] == "" {
			missing = append(missing, f.variable)
		}
	}
	return missing, nil
}

// MakeKeys makes the MissingKeys in SPHERICON_DATA_DIR, and the directory itself. The caller has made sure that the database
// is new: a new key opens nothing an earlier one sealed.
func MakeKeys() (err error) {
	missing, err := MissingKeys()
	if err != nil || len(missing) == 0 {
		return err
	}
	path := filepath.Join(os.Getenv(dataDirVariable), keysDir)
	if err := os.MkdirAll(path, 0o700); err != nil { //nolint:gosec // G703: the operator names the directory in the process environment
		return fmt.Errorf("make the directory of the keys in SPHERICON_DATA_DIR: %w", err)
	}
	dir, err := os.OpenRoot(path)
	if err != nil {
		return fmt.Errorf("open the directory of the keys: %w", err)
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	for _, f := range keyFiles {
		if !slices.Contains(missing, f.variable) {
			continue
		}
		if err := f.create(dir); err != nil {
			return fmt.Errorf("make the key of %s in %s: %w", f.variable, dir.Name(), err)
		}
	}
	return nil
}

// Keys are the two keys as the process has them, from the environment or their files.
func Keys() ([]Key, error) {
	vars, err := environment()
	if err != nil {
		return nil, err
	}
	keys := make([]Key, 0, len(keyFiles))
	for _, f := range keyFiles {
		if vars[f.variable] == "" {
			return nil, fmt.Errorf("%s is not set, and no server has made it", f.variable)
		}
		keys = append(keys, Key{Variable: f.variable, Value: vars[f.variable]})
	}
	return keys, nil
}
