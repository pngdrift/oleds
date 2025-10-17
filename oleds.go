package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"os/exec"
	"math/rand"
	"os/signal"
	"syscall"
	"time"
	"github.com/golang/freetype/truetype"
	"github.com/waxdred/go-i2c-oled"
	"github.com/waxdred/go-i2c-oled/ssd1306"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/font/gofont/goregular"
)

type Stat struct {
	Cpu  string
	Temp string
	Mem  string
	Disk string
}

var gBuf bytes.Buffer
func executeCmd(command string, args ...string) string {
	cmd := exec.Command(command, args...)
	gBuf.Reset()
	cmd.Stdout = &gBuf
	err := cmd.Run()
	if err != nil {
		fmt.Println("Error executing command:", err)
		return ""
	}
	return gBuf.String()
}

func main() {
	syscall.Setpriority(syscall.PRIO_PROCESS, 0, 5)
	oled, err := goi2coled.NewI2c(ssd1306.SSD1306_SWITCHCAPVCC, 64, 128, 0x3C, 1)
	if err != nil {
		panic(err)
	}
	defer oled.Close()
	fnt, err := truetype.Parse(goregular.TTF)
	face := truetype.NewFace(fnt, &truetype.Options{
		Size: 12,
		DPI:  102,
	})
	drawer := &font.Drawer{
		Dst:  oled.Img,
		Src:  &image.Uniform{color.White},
		Face: face,//basicfont.Face7x13,
		Dot:  fixed.Point26_6{fixed.Int26_6(0 * 64), fixed.Int26_6(0 * 64)},
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)

	var stat Stat
	blackUniform := &image.Uniform{color.Black}
	offsetY := 0
	offsetX := 0

	go func() {
		for {
			select {
			case <-done:
				return
			default:
				offsetY = rand.Intn(2)
				offsetX += rand.Intn(3) - 1
				if offsetX > 3 {
					offsetX = 3;
				} else if offsetX < 0 {
					offsetX = 0;
				}
				initialX := fixed.Int26_6(offsetX * 64)
				drawer.Dot.Y = fixed.Int26_6((12 + offsetY)* 64)
				draw.Draw(oled.Img, oled.Img.Bounds(), blackUniform, image.Point{}, draw.Src)
				
				// TODO find better command for cpu
				stat.Cpu = executeCmd("bash", "-c", "vmstat 1 2 | tail -1 | awk '{printf \"cpu_usg=%.0f%%\", 100 - $15}'")
				stat.Temp = executeCmd("bash", "-c", "vcgencmd measure_temp")
				stat.Mem = executeCmd("bash", "-c", "free -m | awk 'NR==2{printf \"mem=%.2f GB\", $3/1024}'")
				// stat.Disk = executeCmd("bash", "-c", "df -h | awk '$NF==\"/\"{printf \"disk=%d/%dGB %s\", $3,$2,$5}'")
				stat.Disk = executeCmd("bash", "-c", "df -h | awk '$NF==\"/\"{printf \"disk=%d/%dGB\", $3,$2}'")
				
				drawer.Dot.X = initialX
				drawer.DrawString(stat.Cpu)
				drawer.Dot.Y += fixed.Int26_6(17 * 64)
				drawer.Dot.X = initialX
				drawer.DrawString(stat.Temp[:len(stat.Temp)-1])
				drawer.Dot.Y += fixed.Int26_6(17 * 64)
				drawer.Dot.X = initialX
				drawer.DrawString(stat.Mem)
				drawer.Dot.Y += fixed.Int26_6(17 * 64)
				drawer.Dot.X = initialX
				drawer.DrawString(stat.Disk)
				oled.Draw()
				oled.Display()
				time.Sleep(time.Second * 5)
			}
		}
	}()
	<-done
	draw.Draw(oled.Img, oled.Img.Bounds(), blackUniform, image.Point{}, draw.Src)
	oled.Draw()
	oled.Display()
	fmt.Printf("Stop programm")
}
