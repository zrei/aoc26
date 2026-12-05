package day5

import (
	"strconv"
	"strings"
)

const (
	BACKSPACE_INSTRUCTION = "bksp"
	OCTAL_INSTRUCTION     = "oct"

	MULTIPLY_SYMBOL = "*"
	DIVIDE_SYMBOL   = "/"
	REPLACE_SYMBOL  = "->"
)

type Instruction interface {
	Execute(int64) int64
}

type AppendInstruction struct {
	appendValue int64
}

func ParseAppendInstruction(instr string) *AppendInstruction {
	appendValue, _ := strconv.ParseInt(instr, 10, 64)
	return &AppendInstruction{
		appendValue: appendValue,
	}
}

func (a *AppendInstruction) Execute(val int64) int64 {
	//fmt.Printf("Execute append instruction with initial val %d, append %d, final value %d", val, a.appendValue, val*10+a.appendValue)
	return val*10 + a.appendValue
}

type MultiplyInstruction struct {
	multiplyValue int64
}

func ParseMultiplyInstruction(instr string) *MultiplyInstruction {
	multiplyValue, _ := strconv.ParseInt(instr[1:], 10, 64)
	return &MultiplyInstruction{
		multiplyValue: multiplyValue,
	}
}

func (m *MultiplyInstruction) Execute(val int64) int64 {
	return val * m.multiplyValue
}

type DivideInstruction struct {
	divideValue int64
}

func ParseDivideInstruction(instr string) *DivideInstruction {
	divideValue, _ := strconv.ParseInt(instr[1:], 10, 64)
	return &DivideInstruction{
		divideValue: divideValue,
	}
}

func (d *DivideInstruction) Execute(val int64) int64 {
	return val / d.divideValue
}

type ReplaceInstruction struct {
	replaceFrom string
	replaceTo   string
}

func ParseReplaceInstruction(instr string) *ReplaceInstruction {
	replaceSymbolIdx := strings.Index(instr, REPLACE_SYMBOL)
	replaceFrom, _ := strconv.ParseInt(instr[:replaceSymbolIdx], 10, 64)
	replaceTo, _ := strconv.ParseInt(instr[replaceSymbolIdx+2:], 10, 64)
	return &ReplaceInstruction{
		replaceFrom: strconv.FormatInt(replaceFrom, 10),
		replaceTo:   strconv.FormatInt(replaceTo, 10),
	}
}

func (r *ReplaceInstruction) Execute(val int64) int64 {
	res, _ := strconv.ParseInt(strings.ReplaceAll(strconv.FormatInt(val, 10), r.replaceFrom, r.replaceTo), 10, 64)
	return res
}

type OctalInstruction struct{}

func NewOctalInstruction() *OctalInstruction {
	return &OctalInstruction{}
}

func (o *OctalInstruction) Execute(val int64) int64 {
	res, _ := strconv.ParseInt(strconv.FormatInt(val, 8), 10, 64)
	return res
}

type BackspaceInstruction struct{}

func NewBackspaceInstruction() *BackspaceInstruction {
	return &BackspaceInstruction{}
}

func (b *BackspaceInstruction) Execute(val int64) int64 {
	return val / 10
}

func ParseInstruction(instr string) Instruction {
	switch {
	case instr == OCTAL_INSTRUCTION:
		return NewOctalInstruction()
	case instr == BACKSPACE_INSTRUCTION:
		return NewBackspaceInstruction()
	case strings.Contains(instr, MULTIPLY_SYMBOL):
		return ParseMultiplyInstruction(instr)
	case strings.Contains(instr, DIVIDE_SYMBOL):
		return ParseDivideInstruction(instr)
	case strings.Contains(instr, REPLACE_SYMBOL):
		return ParseReplaceInstruction(instr)
	default:
		return ParseAppendInstruction(instr)
	}
}
