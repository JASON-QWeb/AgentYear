package main

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
)

var localMachine = hash("local")
var local, extra = newLedger(), newLedger()
var busy atomic.Bool
var running atomic.Pointer[context.CancelFunc]

func progress(done, total int) { message(map[string]int{"done": done, "total": total}) }

var pending *importBatch

func dispatch(action string, paths []string) { handle(action, paths, nil) }

func handle(action string, paths []string, names map[string]string) {
	if action == "cancel" {
		if stop := running.Load(); stop != nil {
			(*stop)()
		}
		return
	}
	if !busy.CompareAndSwap(false, true) {
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	running.Store(&stop)
	go func() {
		defer func() {
			running.Store(nil)
			stop()
			busy.Store(false)
			if recover() != nil {
				message(map[string]string{"error": "读取中断，可以重新扫描或导入其他文件。"})
			}
		}()
		note := ""
		switch action {
		case "scan":
			pending = nil
			home, _ := os.UserHomeDir()
			progress(0, 0)
			result := discover(home).run(ctx, progress)
			if ctx.Err() == nil || len(local.rows) == 0 {
				local = result
			} else {
				note = "已停止扫描，保留上次结果。"
			}
		case "import":
			pending = nil
			progress(0, 0)
			batch := addFiles(paths, ctx)
			if ctx.Err() != nil {
				note = "已取消导入。"
				break
			}
			batch.resolve(readNames(aliasPath()), local, extra)
			if len(batch.missing) > 0 {
				pending = batch
				message(map[string]any{"devices": batch.missing})
				return
			}
			note = batch.commit(extra)
		case "nameImport":
			if pending == nil {
				return
			}
			if err := pending.nameDevices(names, aliasPath()); err != nil {
				message(map[string]any{"devices": pending.missing, "problem": err.Error()})
				return
			}
			note = pending.commit(extra)
			pending = nil
		case "skipNames":
			if pending == nil {
				return
			}
			note = pending.commit(extra)
			pending = nil
		case "discardImport":
			pending = nil
			note = "已取消本次导入。"
		case "clear":
			pending = nil
			extra = newLedger()
			note = "已移除导入数据。"
		case "export":
			if len(paths) != 1 {
				return
			}
			full := newLedger()
			full.merge(local)
			full.merge(extra)
			if err := full.export(paths[0]); err != nil {
				note = "未能保存 CSV，请选择其他位置。"
			} else {
				note = fmt.Sprintf("已导出全部年份，共 %d 条记录。", len(full.rows))
			}
		case "refresh":
		default:
			return
		}
		message(summarize(local, extra, note))
	}()
}
