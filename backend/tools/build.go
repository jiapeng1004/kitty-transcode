//go:build tool

package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var (
	versionFlag = flag.String("version", time.Now().Format("20060102_01:01:01"), "v1.0.0")
	dirTreeFlag = flag.Bool("tree", false, "print project directory tree and exit")
)

func main() {
	flag.Parse()

	if *dirTreeFlag {
		if err := printDirTree("."); err != nil {
			panic(err)
		}
		return
	}

	// version flag作为版本
	command := exec.Command("go", "generate")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	err := command.Run()
	if err != nil {
		panic(err)
	}
	buildTime := time.Now().Format("20060102_01:01:01")
	// 构建应用程序
	command = exec.Command("go", "build", "-ldflags", fmt.Sprintf("-X 'config.Version=%s' -X 'config.BuildTime=%s'", *versionFlag, buildTime))
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	err = command.Run()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Build %s success\n", *versionFlag)

}

func printDirTree(root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}

		// 计算相对路径深度并添加缩进
		relPath, _ := filepath.Rel(root, path)
		depth := strings.Count(relPath, string(os.PathSeparator))
		indent := strings.Repeat("  ", depth)

		fmt.Printf("%s%s\n", indent, d.Name())
		return nil
	})
}
