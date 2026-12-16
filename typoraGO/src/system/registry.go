package system

// 注册表读写：直接用 advapi32 的系统调用，不依赖 golang.org/x/sys 或任何第三方包，
// 也不 fork reg.exe（避免 GBK 解码与控制台窗口闪烁）。

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	keyQueryValue = 0x0001
	keySetValue   = 0x0002
	keyCreateSub  = 0x0004
	keyRead       = 0x00020019 // KEY_READ：标准读权限组合，HKLM 只读也够
	keyAllAccess  = 0x00020000 | keyQueryValue | keySetValue | keyCreateSub
	regSZ         = 1
)

var (
	procRegOpenKeyEx = advapi32.NewProc("RegOpenKeyExW")
	procRegCreateKey = advapi32.NewProc("RegCreateKeyW")
	procRegSetValue  = advapi32.NewProc("RegSetValueExW")
	procRegQueryVal  = advapi32.NewProc("RegQueryValueExW")
	procRegDeleteVal = advapi32.NewProc("RegDeleteValueW")
	procRegDeleteKey = advapi32.NewProc("RegDeleteKeyW")
	procRegLoadKey   = advapi32.NewProc("RegLoadKeyW")
	procRegUnLoadKey = advapi32.NewProc("RegUnLoadKeyW")
)

var advapi32 = syscall.NewLazyDLL("advapi32.dll")

var (
	userHive       syscall.Handle
	userHiveRoot   syscall.Handle
	userHiveSubKey string
)

// UseUserHive 把 HKCU 操作重定向到指定用户的 NTUSER.DAT。
// UAC 提权成内置 Administrator 后，进程自己的 HKCU 会指向另一个账号；
// 激活值必须写回真正运行 Typora 的那个用户，不能写到提权账号下。
func UseUserHive(sid, profile string) error {
	if userHive != 0 {
		return nil
	}
	if sid == "" || profile == "" {
		return nil
	}
	h, err := regOpen(syscall.HKEY_USERS, sid, keyAllAccess)
	if err == nil {
		procRegCloseKey.Call(uintptr(h))
		return nil
	}
	if sid != "" {
		probe, probeErr := regOpen(syscall.HKEY_USERS, sid+`\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`, keyRead)
		if probeErr == nil {
			procRegCloseKey.Call(uintptr(probe))
			return nil
		}
	}
	subKey := "TyporaTool_HKU_" + sid
	ntuser := utf16Ptr(filepath.Join(profile, "NTUSER.DAT"))
	for i := 0; i < 10; i++ {
		name := subKey
		if i > 0 {
			name = subKey + "_" + fmt.Sprint(i)
		}
		r, _, _ := procRegLoadKey.Call(
			uintptr(syscall.HKEY_USERS),
			uintptr(unsafe.Pointer(utf16Ptr(name))),
			uintptr(unsafe.Pointer(ntuser)),
		)
		if r == 0 {
			userHive = syscall.HKEY_USERS
			userHiveRoot = syscall.HKEY_USERS
			userHiveSubKey = name
			return nil
		}
		if r != 5 && r != 183 {
			return fmt.Errorf("加载用户注册表配置单元失败：错误码 %d", r)
		}
	}
	return fmt.Errorf("加载用户注册表配置单元失败：临时键名冲突")
}

// CloseCurrentUserHive 卸载 UseUserHive 加载的临时配置单元。
func CloseCurrentUserHive() {
	if userHive == 0 || userHiveRoot != syscall.HKEY_USERS {
		return
	}
	procRegUnLoadKey.Call(uintptr(userHiveRoot), uintptr(unsafe.Pointer(utf16Ptr(userHiveSubKey))))
}

// currentUserRoot 返回当前配置对应的 HKCU 根键；普通启动直接用 HKCU。
func currentUserRoot() syscall.Handle {
	if userHive != 0 {
		return userHive
	}
	return syscall.HKEY_CURRENT_USER
}

func currentUserSub(prefix string) string {
	if userHive != 0 && userHiveRoot == syscall.HKEY_USERS {
		return userHiveSubKey + `\` + prefix
	}
	return prefix
}

func regOpen(root syscall.Handle, sub string, access uint32) (syscall.Handle, error) {
	var h syscall.Handle
	r, _, _ := procRegOpenKeyEx.Call(
		uintptr(root),
		uintptr(unsafe.Pointer(utf16Ptr(sub))),
		0,
		uintptr(access),
		uintptr(unsafe.Pointer(&h)),
	)
	if r != 0 {
		return 0, fmt.Errorf("打开注册表键失败（%s）：错误码 %d", sub, r)
	}
	return h, nil
}

func regCreate(root syscall.Handle, sub string) (syscall.Handle, error) {
	var h syscall.Handle
	r, _, _ := procRegCreateKey.Call(
		uintptr(root),
		uintptr(unsafe.Pointer(utf16Ptr(sub))),
		uintptr(unsafe.Pointer(&h)),
	)
	if r != 0 {
		return 0, fmt.Errorf("创建注册表键失败（%s）：错误码 %d", sub, r)
	}
	return h, nil
}

func openUserKey(sub string, access uint32) (syscall.Handle, error) {
	root := currentUserRoot()
	h, err := regOpen(root, currentUserSub(sub), access)
	if err == nil {
		return h, nil
	}
	return regCreate(root, currentUserSub(sub))
}

// RegReadString 读取任意根键下的字符串值；值不存在时返回 ("", false)。
// 用 KEY_READ 而非 KEY_ALL_ACCESS：非管理员进程对 HKLM 只有读权限。
func RegReadString(root syscall.Handle, sub, name string) (string, bool) {
	if root == syscall.HKEY_CURRENT_USER && userHive != 0 {
		root = userHive
		sub = currentUserSub(sub)
	}
	h, err := regOpen(root, sub, keyRead)
	if err != nil {
		return "", false
	}
	defer procRegCloseKey.Call(uintptr(h))
	// 第一次调用只探长度：lpType=&typ，lpData=NULL，lpcbData=&size
	n := utf16Ptr(name)
	var typ, size uint32
	r, _, _ := procRegQueryVal.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(n)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		0,
		uintptr(unsafe.Pointer(&size)),
	)
	if r != 0 || size == 0 {
		return "", false
	}
	buf := make([]uint16, size/2+1)
	r, _, _ = procRegQueryVal.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(n)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r != 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

// RegWriteString 在 HKCU 下写入字符串值（REG_SZ）。
func RegWriteString(sub, name, value string) error {
	h, err := openUserKey(sub, keyAllAccess)
	if err != nil {
		return err
	}
	defer procRegCloseKey.Call(uintptr(h))
	val, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	r, _, _ := procRegSetValue.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(utf16Ptr(name))),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&val[0])),
		uintptr(len(val)*2),
	)
	if r != 0 {
		return fmt.Errorf("写入注册表值 %s 失败：错误码 %d", name, r)
	}
	return nil
}

// RegDeleteValue 删除 HKCU 下的值；值不存在视为成功。
func RegDeleteValue(sub, name string) error {
	h, err := regOpen(currentUserRoot(), currentUserSub(sub), keyAllAccess)
	if err != nil {
		return nil // 键都不存在，等价于已删除
	}
	defer procRegCloseKey.Call(uintptr(h))
	procRegDeleteVal.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(utf16Ptr(name))),
	)
	return nil
}

var procRegCloseKey = advapi32.NewProc("RegCloseKey")
