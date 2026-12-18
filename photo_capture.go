package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
)

func snapshotDir() string {
	if dir, err := mygo.App.Path(mygo.PathPictures); err == nil && dir != "" {
		return filepath.Join(dir, "ChristmasTree")
	}
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil && dir != "" {
		return filepath.Join(dir, "snapshots")
	}
	return filepath.Join(os.TempDir(), "ChristmasTree")
}

func saveSnapshot(dir string, png []byte, at time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	stamp := at.Format("20060102-150405")
	path := filepath.Join(dir, "ChristmasTree-"+stamp+".png")
	for n := 2; ; n++ {
		if _, err := os.Stat(path); err != nil {
			break
		}
		path = filepath.Join(dir, fmt.Sprintf("ChristmasTree-%s-%d.png", stamp, n))
	}
	return path, os.WriteFile(path, png, 0o644)
}

func hangPhotos(ctrl *AppController, win *mygo.Window, paths []string, toast func(string, bool)) {
	if len(paths) == 0 {
		return
	}
	if win == nil {
		toast(ctrl.photos.add(paths).message(), false)
		return
	}
	toast(fmt.Sprintf("正在挂上 %d 张照片…", len(paths)), true)
	go func() {
		res := ctrl.photos.add(paths)
		win.Update(func() { toast(res.message(), false) })
	}()
}
