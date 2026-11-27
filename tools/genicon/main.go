// genicon 生成 gitool 应用图标：appicon.png (1024) 与多尺寸 icon.ico。
// 纯标准库实现：4x 超采样抗锯齿 + 手绘贝塞尔路径。
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const (
	SS       = 4            // 超采样倍数
	Size     = 1024         // 最终尺寸
	CanvasSS = Size * SS    // 超采样画布
	Radius   = 224 * SS     // 圆角半径
	Stroke   = 38 * SS      // 线条半径（宽度 76）
	DotR     = 52 * SS      // 节点半径
	RingR    = 63 * SS      // 节点外留白环
)

type Pt struct{ X, Y float64 }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func mixColor(c1, c2 color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(math.Round(lerp(float64(c1.R), float64(c2.R), t))),
		G: uint8(math.Round(lerp(float64(c1.G), float64(c2.G), t))),
		B: uint8(math.Round(lerp(float64(c1.B), float64(c2.B), t))),
		A: 255,
	}
}

// hexColor 解析 #RRGGBB
func hexColor(s string) color.RGBA {
	var r, g, b uint8
	fmt2(s[1:3], &r)
	fmt2(s[3:5], &g)
	fmt2(s[5:7], &b)
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

func fmt2(s string, out *uint8) {
	hi := hexVal(s[0])
	lo := hexVal(s[1])
	*out = hi<<4 | lo
}

func hexVal(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// bgGradient 背景对角渐变 (#202531 → #0E1116)
func bgGradient(x, y int) color.RGBA {
	t := (float64(x)+float64(y)) / (2.0 * float64(CanvasSS))
	return mixColor(hexColor("#212633"), hexColor("#0d1015"), math.Min(1, math.Max(0, t)))
}

// strokeGradient 主干线条渐变（沿 y：sky → indigo）
func strokeGradient(y float64) color.RGBA {
	t := (y - 232*SS) / (850*SS - 232*SS)
	t = math.Min(1, math.Max(0, t))
	return mixColor(hexColor("#818CF8"), hexColor("#38BDF8"), t)
}

func branchGradient(y float64) color.RGBA {
	t := (y - 252*SS) / (612*SS - 252*SS)
	t = math.Min(1, math.Max(0, t))
	return mixColor(hexColor("#8B5CF6"), hexColor("#B4A0FA"), t)
}

func headGradient(y float64) color.RGBA {
	t := (y - 210*SS) / (300 * SS)
	t = math.Min(1, math.Max(0, t))
	return mixColor(hexColor("#F97316"), hexColor("#FDBA74"), t)
}

func insideRoundedRect(x, y int) bool {
	r := float64(Radius)
	w := float64(CanvasSS)
	fx := float64(x)
	fy := float64(y)
	cx := math.Max(r, math.Min(w-r, fx))
	cy := math.Max(r, math.Min(w-r, fy))
	dx := fx - cx
	dy := fy - cy
	return dx*dx+dy*dy <= r*r
}

// bezier 三次贝塞尔采样
func bezier(p0, p1, p2, p3 Pt, n int) []Pt {
	pts := make([]Pt, 0, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		mt := 1 - t
		x := mt*mt*mt*p0.X + 3*mt*mt*t*p1.X + 3*mt*t*t*p2.X + t*t*t*p3.X
		y := mt*mt*mt*p0.Y + 3*mt*mt*t*p1.Y + 3*mt*t*t*p2.Y + t*t*t*p3.Y
		pts = append(pts, Pt{x, y})
	}
	return pts
}

// strokePath 沿路径绘制圆头粗线（逐采样点填充圆盘）
func strokePath(buf []color.RGBA, pts []Pt, colorFn func(y float64) color.RGBA) {
	for _, p := range pts {
		fillDisc(buf, p.X, p.Y, Stroke, colorFn(p.Y))
	}
}

// fillDisc 以 alpha 混合填充圆盘
func fillDisc(buf []color.RGBA, cx, cy, r float64, c color.RGBA) {
	x0 := int(math.Floor(cx - r))
	y0 := int(math.Floor(cy - r))
	x1 := int(math.Ceil(cx + r))
	y1 := int(math.Ceil(cy + r))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 >= CanvasSS {
		x1 = CanvasSS - 1
	}
	if y1 >= CanvasSS {
		y1 = CanvasSS - 1
	}
	r2 := r * r
	for py := y0; py <= y1; py++ {
		for px := x0; px <= x1; px++ {
			dx := float64(px) - cx
			dy := float64(py) - cy
			if dx*dx+dy*dy <= r2 {
				buf[py*CanvasSS+px] = c
			}
		}
	}
}

// fillDiscAA 软边圆盘（用于节点外环的柔和过渡，这里用超采样即可，同 fillDisc）
func drawDot(buf []color.RGBA, cx, cy float64, colorFn func(y float64) color.RGBA) {
	// 外环：用背景渐变色制造与线条的间隙
	bgcx := int(cx)
	bgcy := int(cy)
	bgc := bgGradient(bgcx, bgcy)
	fillDisc(buf, cx, cy, RingR, bgc)
	fillDisc(buf, cx, cy, DotR, colorFn(cy))
}

func downsample(buf []color.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, Size, Size))
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			var r, g, b, a int
			for sy := 0; sy < SS; sy++ {
				for sx := 0; sx < SS; sx++ {
					c := buf[(y*SS+sy)*CanvasSS+(x*SS+sx)]
					r += int(c.R)
					g += int(c.G)
					b += int(c.B)
					a += int(c.A)
				}
			}
			n := SS * SS
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: uint8(a / n),
			})
		}
	}
	return out
}

func resizeRGBA(src *image.RGBA, size int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	factor := float64(Size) / float64(size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// 简化盒式采样：以源图对应的区域平均
			sx0 := int(float64(x) * factor)
			sy0 := int(float64(y) * factor)
			sx1 := int(float64(x+1) * factor)
			sy1 := int(float64(y+1) * factor)
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			if sy1 <= sy0 {
				sy1 = sy0 + 1
			}
			var r, g, b, a int
			n := 0
			for sy := sy0; sy < sy1 && sy < Size; sy++ {
				for sx := sx0; sx < sx1 && sx < Size; sx++ {
					c := src.RGBAAt(sx, sy)
					r += int(c.R)
					g += int(c.G)
					b += int(c.B)
					a += int(c.A)
					n++
				}
			}
			if n > 0 {
				out.SetRGBA(x, y, color.RGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: uint8(a / n)})
			}
		}
	}
	return out
}

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

// buildICO 生成包含 PNG 条目的 ico
func buildICO(sizes []int, img *image.RGBA) []byte {
	type entry struct {
		w, h  int
		blobs []byte
	}
	var entries []entry
	for _, s := range sizes {
		entries = append(entries, entry{s, s, encodePNG(resizeRGBA(img, s))})
	}
	count := len(entries)
	header := make([]byte, 6)
	// ICONDIR: reserved(2)=0, type(2)=1, count(2)
	header[2], header[3] = 1, 0
	header[4] = byte(count)
	header[5] = byte(count >> 8)
	offset := uint32(6 + 16*count)
	var out bytes.Buffer
	out.Write(header)
	for _, e := range entries {
		d := make([]byte, 16)
		if e.w >= 256 {
			d[0], d[1] = 0, 0
		} else {
			d[0] = byte(e.w)
			d[1] = byte(e.h)
		}
		d[2] = 0 // 调色板色数
		d[3] = 0 // 保留
		d[4] = 1 // planes = 1 (LE)
		d[5] = 0
		d[6] = 32 // bpp = 32 (LE)
		d[7] = 0
		sz := uint32(len(e.blobs))
		d[8] = byte(sz)
		d[9] = byte(sz >> 8)
		d[10] = byte(sz >> 16)
		d[11] = byte(sz >> 24)
		d[12] = byte(offset)
		d[13] = byte(offset >> 8)
		d[14] = byte(offset >> 16)
		d[15] = byte(offset >> 24)
		out.Write(d)
		offset += sz
	}
	for _, e := range entries {
		out.Write(e.blobs)
	}
	return out.Bytes()
}

func main() {
	outDir := os.Args[1]
	buf := make([]color.RGBA, CanvasSS*CanvasSS)

	// 1. 背景：圆角矩形 + 对角渐变 + 左上柔光
	for y := 0; y < CanvasSS; y++ {
		for x := 0; x < CanvasSS; x++ {
			if insideRoundedRect(x, y) {
				c := bgGradient(x, y)
				// 柔光：距 (0.28w, 0.24w) 的高光
				dx := float64(x) - 0.28*CanvasSS
				dy := float64(y) - 0.22*CanvasSS
				d := math.Sqrt(dx*dx+dy*dy) / (0.9 * CanvasSS)
				if d < 1 {
					glow := (1 - d) * 26
					c = color.RGBA{
						R: uint8(math.Min(255, float64(c.R)+glow)),
						G: uint8(math.Min(255, float64(c.G)+glow)),
						B: uint8(math.Min(255, float64(c.B)+glow)),
						A: 255,
					}
				}
				buf[y*CanvasSS+x] = c
			}
		}
	}

	// 2. 主干：垂直线 (430, 850) → (430, 232)
	trunk := bezier(Pt{430 * SS, 850 * SS}, Pt{430 * SS, 660 * SS}, Pt{430 * SS, 430 * SS}, Pt{430 * SS, 232 * SS}, 220)
	strokePath(buf, trunk, strokeGradient)

	// 3. 分支：从 (430, 612) 向右鼓出并合并到 (430, 252)
	branch := bezier(Pt{430 * SS, 612 * SS}, Pt{600 * SS, 612 * SS}, Pt{668 * SS, 528 * SS}, Pt{668 * SS, 438 * SS}, 160)
	strokePath(buf, branch, branchGradient)
	branch2 := bezier(Pt{668 * SS, 438 * SS}, Pt{668 * SS, 348 * SS}, Pt{600 * SS, 252 * SS}, Pt{430 * SS, 252 * SS}, 160)
	strokePath(buf, branch2, branchGradient)

	// 4. 提交节点（带外环间隙）
	drawDot(buf, 430*SS, 770*SS, strokeGradient)  // 起点
	drawDot(buf, 430*SS, 612*SS, strokeGradient)  // 分叉点
	drawDot(buf, 668*SS, 438*SS, branchGradient)  // 分支提交
	drawDot(buf, 430*SS, 252*SS, headGradient)    // HEAD

	img := downsample(buf)

	// 5. 输出
	if err := os.MkdirAll(filepath.Join(outDir, "build", "windows"), 0o755); err != nil {
		panic(err)
	}
	pngPath := filepath.Join(outDir, "build", "appicon.png")
	if err := os.WriteFile(pngPath, encodePNG(img), 0o644); err != nil {
		panic(err)
	}
	icoPath := filepath.Join(outDir, "build", "windows", "icon.ico")
	if err := os.WriteFile(icoPath, buildICO([]int{256, 128, 64, 48, 32, 16}, img), 0o644); err != nil {
		panic(err)
	}
	println("generated:", pngPath, "and", icoPath)
}
