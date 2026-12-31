package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/bodgit/sevenzip"
	"github.com/ulikunitz/xz"
)

const minimum = "162.0.2"
const origin = "https://archive.mozilla.org/pub/firefox/releases/"

var versionRE = regexp.MustCompile(`^[1-9][0-9]{1,4}\.[0-9]{1,4}(\.[0-9]{1,4})?$`)

func newer(a, b string) bool {
	parse := func(s string) int64 {
		var n [3]int64
		for i, q := range strings.Split(s, ".") {
			n[i], _ = strconv.ParseInt(q, 10, 32)
		}
		return n[0]*100000000 + n[1]*10000 + n[2]
	}
	return versionRE.MatchString(a) && (!versionRE.MatchString(b) || parse(a) > parse(b))
}
func fetch(raw string, w io.Writer, limit int64, timeout time.Duration) error {
	c := http.Client{Timeout: timeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || req.URL.Scheme != "https" {
			return errors.New("unexpected download redirect")
		}
		return nil
	}}
	res, e := c.Get(raw)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("download failed: %s", res.Status)
	}
	n, e := io.Copy(w, io.LimitReader(res.Body, limit+1))
	if n > limit {
		return errors.New("download exceeds size limit")
	}
	return e
}
func latest() (string, error) {
	var b bytes.Buffer
	if e := fetch("https://product-details.mozilla.org/1.0/firefox_versions.json", &b, 1<<20, 20*time.Second); e != nil {
		return "", e
	}
	var o struct {
		Version string `json:"LATEST_FIREFOX_VERSION"`
	}
	if json.Unmarshal(b.Bytes(), &o) != nil || !versionRE.MatchString(o.Version) || newer(minimum, o.Version) {
		return "", errors.New("invalid or outdated release information")
	}
	return o.Version, nil
}
func packageName(ver, platform string) string {
	if platform == "windows" {
		return "win64/en-US/Firefox Setup " + ver + ".exe"
	}
	return "linux-x86_64/en-US/firefox-" + ver + ".tar.xz"
}
func checkManifest(data, sig []byte, name string) (string, error) {
	keys, e := openpgp.ReadArmoredKeyRing(bytes.NewReader(asset("release-key.asc")))
	if e != nil {
		return "", e
	}
	signer, e := openpgp.CheckArmoredDetachedSignature(keys, bytes.NewReader(data), bytes.NewReader(sig), nil)
	if e != nil {
		return "", fmt.Errorf("release signature: %w", e)
	}
	if fmt.Sprintf("%X", signer.PrimaryKey.Fingerprint) != "14F26682D0916CDD81E37B6D61B7B526D98F0353" {
		return "", errors.New("unexpected release signer")
	}
	for _, line := range strings.Split(string(data), "\n") {
		h, p, ok := strings.Cut(line, "  ")
		if ok && p == name && len(h) == 128 {
			if _, e := hex.DecodeString(h); e == nil {
				return h, nil
			}
		}
	}
	return "", errors.New("package missing from signed checksums")
}
func download(dest, ver, platform string, report func(string)) error {
	if !versionRE.MatchString(ver) || newer(minimum, ver) {
		return errors.New("unsupported release")
	}
	base := origin + ver + "/"
	var data, sig bytes.Buffer
	for suffix, b := range map[string]*bytes.Buffer{"SHA512SUMS": &data, "SHA512SUMS.asc": &sig} {
		if e := fetch(base+suffix, b, 8<<20, time.Minute); e != nil {
			return e
		}
	}
	name := packageName(ver, platform)
	expected, e := checkManifest(data.Bytes(), sig.Bytes(), name)
	if e != nil {
		return e
	}
	report("George is on the pit wall. Downloading engine " + ver + " (about 100 MB)...")
	out, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	h := sha512.New()
	u := url.URL{Path: name}
	e = fetch(base+u.EscapedPath(), io.MultiWriter(out, h), 350<<20, 15*time.Minute)
	closeErr := out.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if hex.EncodeToString(h.Sum(nil)) != expected {
		return errors.New("engine checksum mismatch, installation cancelled")
	}
	return nil
}
func extract(path, app, platform string) error {
	if e := os.MkdirAll(app, 0700); e != nil {
		return e
	}
	root, e := os.OpenRoot(app)
	if e != nil {
		return e
	}
	defer root.Close()
	var total int64
	write := func(p string, r io.Reader, mode os.FileMode) error {
		if !filepath.IsLocal(p) || strings.Contains(p, ":") {
			return errors.New("unsafe package path")
		}
		if d := filepath.Dir(p); d != "." {
			if err := os.MkdirAll(filepath.Join(app, d), 0700); err != nil {
				return err
			}
		}
		out, e := root.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|(mode&0100))
		if e != nil {
			return e
		}
		n, e := io.Copy(out, io.LimitReader(r, (1024<<20)+1-total))
		total += n
		closed := out.Close()
		if total > 1024<<20 {
			return errors.New("expanded package too large")
		}
		if e != nil {
			return e
		}
		return closed
	}
	if platform == "windows" {
		z, e := sevenzip.OpenReader(path)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, f := range z.File {
			name, ok := strings.CutPrefix(strings.ReplaceAll(f.Name, "\\", "/"), "core/")
			if !ok || f.FileInfo().IsDir() {
				continue
			}
			r, e := f.Open()
			if e != nil {
				return e
			}
			e = write(filepath.FromSlash(name), r, 0600)
			r.Close()
			if e != nil {
				return e
			}
		}
	} else {
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		x, e := xz.NewReader(f)
		if e != nil {
			return e
		}
		archive := tar.NewReader(x)
		for {
			h, e := archive.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				return e
			}
			if h.Typeflag == tar.TypeDir {
				continue
			}
			name, ok := strings.CutPrefix(h.Name, "firefox/")
			if !ok || h.Typeflag != tar.TypeReg {
				return fmt.Errorf("unexpected engine file %q", h.Name)
			}
			if e = write(name, archive, h.FileInfo().Mode()); e != nil {
				return e
			}
		}
	}
	return nil
}
