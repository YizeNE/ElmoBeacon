package capture

import (
	"bytes"
	"os"
	"os/exec"

	"github.com/pkg/errors"
)

// ErrCertDeclined 用户拒绝安装抓包证书。
var ErrCertDeclined = errors.New("capture.cert.declined")

// ErrCertInstall 证书安装失败。
var ErrCertInstall = errors.New("capture.cert.install")

// IsCATrusted 检查根证书是否已存在于当前用户的“受信任的根证书颁发机构”存储。
func IsCATrusted() (bool, error) {
	out, err := exec.Command("certutil", "-user", "-store", "Root").Output()
	if err != nil {
		// certutil 在存储为空等情况也可能返回非零，输出中若包含证书名则视为已安装
		if len(out) == 0 {
			return false, errors.Wrap(err, "failed to list user root store")
		}
	}
	return containsSubject(out, caCommonName), nil
}

// InstallCA 将根证书安装到当前用户的“受信任的根证书颁发机构”存储。
func InstallCA(certPath string) error {
	out, err := exec.Command("certutil", "-user", "-addstore", "-f", "Root", certPath).CombinedOutput()
	if err != nil {
		return errors.Wrapf(err, "certutil addstore failed: %s", string(out))
	}
	trusted, checkErr := IsCATrusted()
	if checkErr != nil || !trusted {
		return ErrCertInstall
	}
	return nil
}

// EnsureCATrusted 确保抓包根证书已受信任。
// 已受信任则直接返回；否则在从未征得同意时调用 ask 征求用户同意，再执行安装。
func EnsureCATrusted(certPath, consentPath string, ask func() (bool, error)) error {
	trusted, err := IsCATrusted()
	if err == nil && trusted {
		return nil
	}

	consented, err := isConsented(consentPath)
	if err != nil {
		return errors.Wrap(err, "failed to read cert consent state")
	}
	if !consented {
		ok, err := ask()
		if err != nil {
			return err
		}
		if !ok {
			return ErrCertDeclined
		}
		if err := saveConsent(consentPath); err != nil {
			return errors.Wrap(err, "failed to save cert consent")
		}
	}

	if err := InstallCA(certPath); err != nil {
		return err
	}
	return nil
}

func isConsented(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func saveConsent(path string) error {
	return os.WriteFile(path, []byte("granted"), 0o644)
}

// containsSubject 在 certutil 输出中查找证书主题。
// certutil 输出编码不确定（可能为 UTF-8/本地代码页或 UTF-16LE），因此两种编码都匹配。
func containsSubject(out []byte, subject string) bool {
	if bytes.Contains(out, []byte(subject)) {
		return true
	}
	pattern := make([]byte, 0, len(subject)*2)
	for i := 0; i < len(subject); i++ {
		pattern = append(pattern, subject[i], 0)
	}
	return bytes.Contains(out, pattern)
}
