package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Only bundle application resources and licenses. No build directories or user files.
//
//go:embed build/ui/index.html build/ui/styles.css build/ui/inter.woff2 build/ui/annual.js build/ui/LICENSES.txt
var webAssets embed.FS

var windowContext context.Context

func machineType() string { return "Windows PC" }

func message(data any) {
	if encoded, err := json.Marshal(data); err == nil {
		runtime.WindowExecJS(windowContext, "window.update("+string(encoded)+")")
	}
}

type Desktop struct{ english atomic.Bool }

func (d *Desktop) SystemLanguage() string {
	lang, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if lang&0x3ff == 4 {
		return "zh"
	}
	return "en"
}
func (d *Desktop) SetLanguage(lang string) {
	d.english.Store(lang == "en")
	runtime.WindowSetTitle(windowContext, d.text("你和Agent的年度回顾", "Your Year with Agents"))
}
func (d *Desktop) text(zh, en string) string {
	if d.english.Load() {
		return en
	}
	return zh
}

func savePath(name, ext string, filters []runtime.FileFilter) (string, error) {
	dest, err := runtime.SaveFileDialog(windowContext, runtime.SaveDialogOptions{DefaultFilename: name, Filters: filters})
	if err != nil || dest == "" || strings.EqualFold(filepath.Ext(dest), ext) {
		return dest, err
	}
	// Never silently overwrite a different file than the one the picker confirmed.
	dest += ext
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return "", fmt.Errorf("目标文件已存在，请选择其他文件名")
	}
	return dest, nil
}

// Paths always come from the system picker, never from JavaScript.
func (d *Desktop) Command(action string, year int, png string, names map[string]string) error {
	ctx := windowContext
	csv := []runtime.FileFilter{{DisplayName: d.text("年度回顾或 Grok Build 用量 (*.csv)", "AgentYear or Grok Build usage (*.csv)"), Pattern: "*.csv"}}
	switch action {
	case "openRepository":
		runtime.BrowserOpenURL(ctx, "https://github.com/JASON-QWeb/AgentYear")
	case "nameImport":
		handle(action, nil, names)
	case "scan", "refresh", "cancel", "clear", "discardImport", "skipNames":
		dispatch(action, nil)
	case "import":
		paths, err := runtime.OpenMultipleFilesDialog(ctx, runtime.OpenDialogOptions{Title: d.text("导入其他电脑的 CSV", "Import CSV files"), Filters: csv})
		if err != nil {
			return err
		}
		if len(paths) > 0 {
			dispatch("import", paths)
		}
	case "folder":
		dir, err := runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: d.text("选择会话目录", "Choose a session folder"), ShowHiddenFiles: true})
		if err != nil {
			return err
		}
		if dir != "" {
			dispatch("import", []string{dir})
		}
	case "saveAll":
		name := fmt.Sprintf(d.text("你和Agent的年度回顾 %d.zip", "AgentYear %d.zip"), year)
		dest, err := savePath(name, ".zip", []runtime.FileFilter{{DisplayName: d.text("ZIP 压缩包 (*.zip)", "ZIP archive (*.zip)"), Pattern: "*.zip"}})
		saveAllImages(dest, png, err)
	case "export", "save":
		ext, name, filters := ".csv", d.text("你和Agent的年度回顾 · 全部年份.csv", "AgentYear - All years.csv"), csv
		var data []byte
		if action == "save" {
			if len(png) > 24000000 {
				return fmt.Errorf("图片过大")
			}
			decoded, err := base64.StdEncoding.DecodeString(png)
			if err != nil || !bytes.HasPrefix(decoded, []byte("\x89PNG\r\n\x1a\n")) {
				return fmt.Errorf("图片格式无效")
			}
			data = decoded
			name, ext, filters = fmt.Sprintf(d.text("你和Agent的年度回顾 %d.png", "AgentYear %d.png"), year), ".png", []runtime.FileFilter{{DisplayName: d.text("PNG 图片 (*.png)", "PNG image (*.png)"), Pattern: "*.png"}}
		}
		dest, err := savePath(name, ext, filters)
		if err != nil || dest == "" {
			return err
		}
		if action == "save" {
			if err := os.WriteFile(dest, data, 0600); err != nil {
				return err
			}
			offerStar("save")
			return nil
		}
		dispatch("export", []string{dest})
	}
	return nil
}

func main() {
	root, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(root, "AgentYear")
	localMachine = installationHash(dir)
	assets, err := fs.Sub(webAssets, "build/ui")
	if err != nil {
		panic(err)
	}
	if err = wails.Run(&options.App{
		Title: "AgentYear", Width: 1100, Height: 730, MinWidth: 760, MinHeight: 525,
		BackgroundColour: options.NewRGB(213, 196, 255),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(ctx context.Context) { windowContext = ctx },
		Bind:             []interface{}{&Desktop{}},
		Windows:          &windows.Options{WebviewUserDataPath: filepath.Join(dir, "WebView2"), DLLSearchPaths: windows.DLLSearchSystem32},
	}); err != nil {
		panic(err)
	}
}
