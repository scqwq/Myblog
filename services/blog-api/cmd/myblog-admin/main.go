package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/scqwq/myblog/services/blog-api/internal/account"
	"github.com/scqwq/myblog/services/internal/appenv"
	"github.com/scqwq/myblog/services/internal/database"
	"golang.org/x/term"
)

const passwordFile = ".myblog-admin-password"

func main() {
	mode := "grant"
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	if len(os.Args) > 2 || (mode != "grant" && mode != "transfer" && mode != "set-password") {
		fmt.Fprintln(os.Stderr, "用法：myblog-admin [grant | transfer | set-password]")
		os.Exit(2)
	}
	if err := run(mode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(mode string) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("请在服务器的交互终端运行此命令")
	}
	hash, err := readHash()
	if mode == "set-password" && (err == nil || errors.Is(err, os.ErrNotExist)) {
		return setPassword(hash)
	}
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("未设置运维口令。请先运行 set-password")
	}
	if err != nil {
		return err
	}
	input := bufio.NewReader(os.Stdin)
	email, err := prompt(input, "邮箱：")
	if err != nil {
		return err
	}
	if err := verifyPassword("运维口令：", hash); err != nil {
		return err
	}
	if err := appenv.Load(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	db, closeDB, err := database.OpenPostgres(ctx)
	cancel()
	if err != nil {
		return err
	}
	defer closeDB()
	accounts := account.New(db, nil, nil)
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	user, err := accounts.FindOwnerTarget(ctx, email)
	cancel()
	if err != nil {
		return err
	}
	action := "授予站主权限"
	if mode == "transfer" {
		action = "转移站主权限"
	}
	fmt.Printf("%s给 %q <%s>（user_id=%d）\n", action, user.Nickname, user.Email, user.ID)
	confirm, err := prompt(input, "输入 yes 确认：")
	if err != nil {
		return err
	}
	if confirm != "yes" {
		return errors.New("已取消")
	}
	ctx, cancel = context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	changed, err := accounts.ChangeOwner(ctx, user, mode == "transfer")
	if err != nil {
		return err
	}
	if changed {
		fmt.Printf("已%s。\n", action)
	} else {
		fmt.Println("该账号已是站主。")
	}
	return nil
}

func prompt(input *bufio.Reader, message string) (string, error) {
	fmt.Print(message)
	value, err := input.ReadString('\n')
	return strings.TrimSpace(value), err
}

func secret(message string) (string, error) {
	fmt.Print(message)
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	return string(value), err
}

func verifyPassword(message, hash string) error {
	password, err := secret(message)
	if err != nil {
		return err
	}
	if !account.CheckOperatorPassword(password, hash) {
		return errors.New("运维口令错误")
	}
	return nil
}

func readHash() (string, error) {
	info, err := os.Lstat(passwordFile)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 512 ||
		(runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", errors.New("运维口令文件必须是仅当前用户可访问的普通文件（Linux 权限 0600）")
	}
	data, err := os.ReadFile(passwordFile)
	return strings.TrimSpace(string(data)), err
}

func setPassword(existing string) error {
	if existing != "" {
		if err := verifyPassword("当前运维口令：", existing); err != nil {
			return err
		}
	}
	password, err := secret("新运维口令：")
	if err != nil {
		return err
	}
	confirm, err := secret("再次输入：")
	if err != nil {
		return err
	}
	if password != confirm {
		return errors.New("两次输入不一致")
	}
	hash, err := account.HashOperatorPassword(password)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(passwordFile), passwordFile+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = fmt.Fprintln(file, hash)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), passwordFile); err != nil {
		return err
	}
	fmt.Println("运维口令已保存。")
	return nil
}
