package main

import (
	"log"
	"os"

	aw "github.com/deanishe/awgo"
)

func main() {
	// 同一个二进制有三个入口：一次性后台刷新、Alfred Script Filter，
	// 以及便于诊断的命令行模式。后台刷新必须最先判断。
	if isSnapshotRefreshInvocation(os.Args) {
		if err := runSnapshotRefresh(os.Args[2:]); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}
	if os.Getenv("alfred_workflow_bundleid") != "" {
		wf := aw.New()
		wf.Run(func() {
			runWithAlfred(wf)
		})
		return
	}
	if err := runStandalone(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
