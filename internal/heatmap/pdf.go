package heatmap

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"fmt"
	"strconv"
)

//go:embed assets/legend.txt
var legend []byte

//go:embed assets/sRGB.icc
var profile []byte

func (c *Chart) content() []byte {
	var b bytes.Buffer
	b.WriteString("1 J 1 j q\nQ q 14.40 14.40 547.20 547.20 re W n\n")
	fill, stroke := -1, -1
	paint := func(color RGB, outline bool) {
		key := int(color[0])<<16 | int(color[1])<<8 | int(color[2])
		last, op := &fill, "scn"
		if outline {
			last, op = &stroke, "SCN"
		}
		if key == *last {
			return
		}
		if *last < 0 {
			if outline {
				b.WriteString("/sRGB CS\n")
			} else {
				b.WriteString("/sRGB cs\n")
			}
		}
		fmt.Fprintf(&b, "%.3f %.3f %.3f %s\n", float64(color[0])/255, float64(color[1])/255, float64(color[2])/255, op)
		if outline && *last < 0 {
			b.WriteString("0.75 w\n[] 0 d\n1 J\n1 j\n10.00 M\n")
		}
		*last = key
	}
	text := func(labels []Label) {
		for _, l := range labels {
			b.WriteString("BT\n")
			paint(RGB{}, false)
			fmt.Fprintf(&b, "/F2 1 Tf %.2f %.2f %.2f %.2f %.2f %.2f Tm %s\nET\n", l.dx, l.dy, -l.dy, l.dx, l.Pos.X, l.Pos.Y, l.operand)
		}
	}
	text(c.Rows)
	var line [64]byte
	for _, shape := range c.Paths {
		if shape.Closed {
			paint(shape.Color, false)
		}
		paint(shape.Color, true)
		op := byte('m')
		for _, p := range shape.Points {
			buf := strconv.AppendFloat(line[:0], p.X, 'f', 2, 64)
			buf = strconv.AppendFloat(append(buf, ' '), p.Y, 'f', 2, 64)
			b.Write(append(buf, ' ', op, '\n'))
			op = 'l'
		}
		if shape.Closed {
			b.WriteString("h B\n")
		} else {
			b.WriteString("S\n")
		}
	}
	text(c.Columns)
	if c.Settings.Legend {
		b.Write(bytes.ReplaceAll(legend, []byte("\r\n"), []byte("\n")))
	} else {
		b.WriteString("Q\n")
	}
	return b.Bytes()
}

func compressPDF(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c *Chart) pdf() ([]byte, error) {
	page, err := compressPDF(c.content())
	if err != nil {
		return nil, err
	}
	icc, err := compressPDF(profile)
	if err != nil {
		return nil, err
	}
	info := "/Title (Circular heatmap)\n/Producer (CircosHeatGUI)"
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\x81\xe2\x81\xe3\x81\xcf\x81\xd3\\r\n")
	var offsets [12]int
	obj := func(i int, s string) {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i, s)
	}
	stream := func(data []byte, prefix, sep string) string {
		return fmt.Sprintf("%s/Length %d /Filter /FlateDecode%s>>\nstream\n%sendstream", prefix, len(data), sep, data)
	}
	obj(1, "<<\n"+info+"\n>>")
	obj(2, "<< /Type /Catalog /Pages 3 0 R >>")
	obj(7, "<< /Type /Page /Parent 3 0 R /Contents 8 0 R /Resources 4 0 R >>")
	obj(8, stream(page, "<<\n", "\n"))
	obj(3, "<< /Type /Pages /Kids [ 7 0 R ] /Count 1 /MediaBox [0 0 576 576] >>")
	obj(4, "<<\n/ProcSet [/PDF /Text]\n/Font <</F2 10 0 R /F3 11 0 R >>\n/ExtGState << >>\n/ColorSpace << /sRGB 5 0 R >>\n>>")
	obj(5, "[/ICCBased 6 0 R]")
	obj(6, stream(icc, "<< /Alternate /DeviceRGB /N 3 ", " "))
	obj(9, "<<\n/Type /Encoding /BaseEncoding /WinAnsiEncoding\n/Differences [ 45/minus ]\n>>")
	for i, font := range []string{"Helvetica", "Helvetica-Bold"} {
		obj(i+10, fmt.Sprintf("<< /Type /Font /Subtype /Type1 /Name /F%d /BaseFont /%s\n/Encoding 9 0 R >>", i+2, font))
	}
	start := out.Len()
	out.WriteString("xref\n0 12\n0000000000 65535 f \n")
	for _, pos := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", pos)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size 12 /Info 1 0 R /Root 2 0 R >>\nstartxref\n%d\n%%%%EOF\n", start)
	return out.Bytes(), nil
}
