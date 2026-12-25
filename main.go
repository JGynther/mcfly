package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"syscall"
)

const (
	dataDir     = "/data/minecraft"
	defaultsDir = "/etc/minecraft"
	java        = "/usr/bin/java"
	uid         = 10001

	properties = "server.properties"
	whitelist  = "whitelist.json"
	ops        = "ops.json"
)

func main() {
	must(prepareVolume())
	must(os.Chdir(dataDir))
	must(os.Setenv("HOME", dataDir))

	must(copyDefaultIfMissing(properties))
	must(copyDefaultIfMissing(whitelist))
	must(copyDefaultIfMissing(ops))

	args := []string{
		java, // argv[0] should be the name
		"-Xms1G",
		"-Xmx4G",
		"-XX:+UseG1GC",
		"-XX:+UseCompactObjectHeaders",
		"-Xlog:gc",
		"-Dcom.mojang.eula.agree=true",
		"-Duser.home=" + dataDir,
		"-jar", "/opt/minecraft/paper.jar", "--nogui",
	}

	must(syscall.Exec(java, args, os.Environ()))
}

func prepareVolume() error {
	err := os.Mkdir(dataDir, 0750)
	if err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}

	must(os.Lchown(dataDir, uid, uid))

	must(syscall.Setgroups(nil))
	must(syscall.Setgid(uid))
	must(syscall.Setuid(uid))

	return nil
}

func copyDefaultIfMissing(name string) error {
	target := filepath.Join(dataDir, name)

	_, err := os.Lstat(target)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	data, err := os.ReadFile(filepath.Join(defaultsDir, name))
	if err != nil {
		return err
	}

	return os.WriteFile(target, data, 0600)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
