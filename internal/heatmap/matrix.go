package heatmap

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed assets/gradient.bin
var ramp []byte

type RGB [3]byte

// ColorFor maps a row z-score onto the calibrated blue-white-red scale.
func ColorFor(z float64) RGB {
	count := func(channel int) byte {
		return byte(sort.Search(255, func(i int) bool {
			offset := (channel*255 + i) * 8
			return math.Float64frombits(binary.LittleEndian.Uint64(ramp[offset:])) > z
		}))
	}
	if z <= 0.3 {
		return RGB{count(0), count(1), 255}
	}
	return RGB{255, 255 - count(2), 255 - count(3)}
}

type Matrix struct {
	Rows, Columns []string
	Values        [][]float64
}

var decimal = regexp.MustCompile("^[+-]?(?:[0-9]+(?:[.][0-9]*)?|[.][0-9]+)(?:[Ee][+-]?[0-9]+)?$")
var badName = regexp.MustCompile("[^a-zA-Z0-9_.]")
var nameStart = regexp.MustCompile("^[a-zA-Z]|^[.]([^0-9]|$)")

// Mirror R's check.names, reserving even suffixes already used later in the header.
func columnNames(names []string) []string {
	reserved := " if else repeat while function for in next break TRUE FALSE NULL Inf NaN NA NA_integer_ NA_real_ NA_complex_ NA_character_ "
	used, seen := map[string]bool{}, map[string]bool{}
	for i, s := range names {
		if !nameStart.MatchString(s) {
			s = "X" + s
		}
		s = badName.ReplaceAllString(s, ".")
		if strings.Contains(reserved, " "+s+" ") {
			s += "."
		}
		names[i] = s
		used[s] = true
	}
	for i, s := range names {
		if seen[s] {
			for n := 1; ; n++ {
				candidate := s + "." + strconv.Itoa(n)
				if !used[candidate] {
					names[i] = candidate
					used[candidate] = true
					break
				}
			}
		}
		seen[s] = true
	}
	return names
}

func validText(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 || r == '#' {
			return false
		}
	}
	return true
}

func readMatrix(data []byte) (*Matrix, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	header, err := r.Read()
	if err != nil || len(header) < 3 {
		return nil, fmt.Errorf("CSV 需要表头、首列行名及至少两列数值。")
	}
	for _, s := range header {
		if !validText(s) {
			return nil, fmt.Errorf("表头仅支持不含 # 的可打印 ASCII 字符。")
		}
	}
	m := &Matrix{Columns: columnNames(header[1:])}
	seen := make(map[string]bool)
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV 格式有误，请检查列数和引号。%w", err)
		}
		name := row[0]
		if name == "" || !validText(name) {
			return nil, fmt.Errorf("第 %d 行需要不含 # 的可打印 ASCII 行名。", len(m.Rows)+2)
		}
		if seen[name] {
			return nil, fmt.Errorf("行名重复：%s", name)
		}
		seen[name] = true
		values := make([]float64, len(m.Columns))
		for j, value := range row[1:] {
			value = strings.TrimSpace(value)
			switch value {
			case "", "NA", "NaN":
				values[j] = math.NaN()
			default:
				v, err := strconv.ParseFloat(value, 64)
				if err != nil || !decimal.MatchString(value) {
					return nil, fmt.Errorf("行 %s，列 %s 需要有限数值或 NA。", name, m.Columns[j])
				}
				values[j] = v
			}
		}
		if err := normalize(values); err != nil {
			return nil, err
		}
		m.Rows = append(m.Rows, name)
		m.Values = append(m.Values, values)
	}
	if len(m.Rows) == 0 {
		return nil, fmt.Errorf("CSV 表头下需要至少一行数据。")
	}
	return m, nil
}

// Round the exact mean once and sum the rounded squares without cancellation.
func normalize(v []float64) error {
	var total, tmp big.Rat
	var n int64
	for _, x := range v {
		if !math.IsNaN(x) {
			n++
			total.Add(&total, tmp.SetFloat64(x))
		}
	}
	if n < 2 {
		clear(v)
		return nil
	}
	mean, _ := total.Quo(&total, tmp.SetInt64(n)).Float64()
	total.SetInt64(0)
	for i, x := range v {
		if math.IsNaN(x) {
			v[i] = 0
			continue
		}
		d := x - mean
		if tmp.SetFloat64(d*d) == nil {
			return fmt.Errorf("数值超出支持范围。")
		}
		total.Add(&total, &tmp)
		v[i] = d
	}
	sum, _ := total.Float64()
	if math.IsInf(sum, 0) {
		return fmt.Errorf("数值超出支持范围。")
	}
	sd := math.Sqrt(sum / float64(n-1))
	if sd == 0 {
		clear(v)
		return nil
	}
	for i := range v {
		v[i] /= sd
	}
	return nil
}
