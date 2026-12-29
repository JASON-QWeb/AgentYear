package main

/*
#cgo CFLAGS: -mmacosx-version-min=14.0
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework UniformTypeIdentifiers -mmacosx-version-min=14.0
#include <stdlib.h>
void startApp(void);
char *installationID(void);
void deliver(const char*);
*/
import "C"
import (
	"context"
	"encoding/json"
	"os/exec"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/tidwall/gjson"
)

var machineType = sync.OnceValue(func() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, "/usr/sbin/system_profiler", "SPHardwareDataType", "-json").Output()
	if err == nil {
		name := gjson.GetBytes(b, "SPHardwareDataType.0.machine_name").Str
		if validMachine.MatchString(name) {
			return name
		}
	}
	return "Mac"
})

func message(data any) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return
	}
	c := C.CString(string(encoded))
	defer C.free(unsafe.Pointer(c))
	C.deliver(c)
}

//export imageExported
func imageExported(action *C.char) {
	offerStar(C.GoString(action))
}

//export saveImageZIP
func saveImageZIP(path, payload *C.char) {
	go saveAllImages(C.GoString(path), C.GoString(payload), nil)
}

//export command
func command(data *C.char) {
	var req struct {
		Action string
		Paths  []string
		Names  map[string]string
	}
	if json.Unmarshal([]byte(C.GoString(data)), &req) == nil {
		handle(req.Action, req.Paths, req.Names)
	}
}

func main() {
	runtime.LockOSThread()
	key := C.installationID()
	// Keep the v2 CSV namespace so older exports still match this installation.
	localMachine = hash("pp-wrapped", C.GoString(key))
	C.free(unsafe.Pointer(key))
	C.startApp()
}
