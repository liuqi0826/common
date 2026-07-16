package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	imgfmt "github.com/liuqi0826/common/format/image"
)

// 演示 format/image：自动识别输入格式并转成 PNG。
func main() {
	in, err := resolveInputPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage: %s <input.(png|jpg|jpeg|gif|bmp|webp|tif|tiff)> [output.png]\n", os.Args[0])
		os.Exit(1)
	}
	out := resolveOutputPath(in)
	if len(os.Args) >= 3 {
		out = os.Args[2]
	}

	data, err := os.ReadFile(in)
	if err != nil {
		panic(err)
	}
	img, format, err := imgfmt.Decode(data)
	if err != nil {
		panic(err)
	}

	encoded, err := imgfmt.Encode(img, imgfmt.FormatPNG, imgfmt.DefaultEncodeOptions())
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(out, encoded, 0o644); err != nil {
		panic(err)
	}

	fmt.Printf("decoded %s (%s)\n", in, format)
	fmt.Printf("size: %dx%d\n", img.Width, img.Height)
	fmt.Printf("wrote %s (%d bytes)\n", out, len(encoded))
}

func resolveInputPath() (string, error) {
	if len(os.Args) >= 2 {
		return os.Args[1], nil
	}
	patterns := []string{"*.png", "*.jpg", "*.jpeg", "*.gif", "*.bmp", "*.webp", "*.tif", "*.tiff"}
	for _, pat := range patterns {
		if path, ok := firstGlob(pat); ok {
			return path, nil
		}
		if path, ok := firstGlob(filepath.Join("examples", "convert", pat)); ok {
			return path, nil
		}
	}
	return "", fmt.Errorf("no image file")
}

func resolveOutputPath(in string) string {
	ext := filepath.Ext(in)
	base := strings.TrimSuffix(in, ext)
	return base + "_out.png"
}

func firstGlob(pattern string) (string, bool) {
	matches, _ := filepath.Glob(pattern)
	if len(matches) == 0 {
		return "", false
	}
	return matches[0], true
}
