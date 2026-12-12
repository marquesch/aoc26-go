package rythmicfactory

import (
	"strconv"
	"strings"
)

type button interface {
	Press(string) string
}

type appendButton struct {
	Value string
}

func (b *appendButton) Press(v string) string {
	if v == "0" {
		return b.Value
	}
	return v + b.Value
}

type multButton struct {
	Value int
}

func (b *multButton) Press(v string) string {
	val, _ := strconv.Atoi(v)
	return strconv.Itoa(val * b.Value)
}

type divButton struct {
	Value int
}

func (b *divButton) Press(v string) string {
	val, _ := strconv.Atoi(v)
	return strconv.Itoa(val / b.Value)
}

type replButton struct {
	ValueFrom string
	ValueTo   string
}

func (b *replButton) Press(v string) string {
	return strings.ReplaceAll(v, b.ValueFrom, b.ValueTo)
}

type octButton struct{}

func (b *octButton) Press(v string) string {
	val, _ := strconv.Atoi(v)
	return strconv.FormatInt(int64(val), 8)
}

type bkspButton struct{}

func (b *bkspButton) Press(v string) string {
	v = v[:len(v)-1]
	if v == "" {
		v = "0"
	}
	return v
}

func constrainedExec(v string, btn button, maxLen int) string {
	val := btn.Press(v)
	if len(val) > maxLen {
		return v
	}
	return val
}
