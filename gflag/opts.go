package gflag

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gookit/gcli/v3/internal/helper"
	"github.com/gookit/goutil/cflag"
	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/envutil"
	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/strutil"
)

const (
	shortSepRune = ','
	shortSepChar = ","
)

// DefaultOptWidth for render help
var DefaultOptWidth = 20

// CliOpts cli options management
type CliOpts struct {
	// name inherited from gcli.Command
	name string

	// the options flag set
	fSet *FlagSet
	// metadata for all options, key is option name.
	opts map[string]*CliOpt
	// all cli option names, without short names.
	//
	// format: {name: length} // TODO delete, move len to opts.
	names map[string]int
	// support option category
	categories []OptCategory
	// flag name max length. useful for render help
	// eg: "-V, --version" length is 13
	optMaxLen int
	// short names map for options. format: {short: name}
	//
	// eg. {"n": "name", "o": "opt"}
	shorts map[string]string
	// exist short names. useful for render help
	hasShort bool
}

// InitFlagSet create and init flag.FlagSet
func (co *CliOpts) InitFlagSet() {
	if co.fSet != nil {
		return
	}

	if co.name == "" {
		co.name = "flags"
	}
	co.fSet = NewFlagSet(co.name, flag.ContinueOnError)
	// disable output internal error message on parse flags
	// ops.fSet.SetOutput(io.Discard)
	// nothing to do ... render usage on after parsed
	co.fSet.Usage = func() {}
	co.optMaxLen = DefaultOptWidth
}

// SetName for CliArgs
func (co *CliOpts) SetName(name string) {
	co.name = name
}

// FSet get the raw *flag.FlagSet
func (co *CliOpts) FSet() *FlagSet { return co.fSet }

// SetFlagSet set the raw *FlagSet
func (co *CliOpts) SetFlagSet(fSet *FlagSet) { co.fSet = fSet }

/***********************************************************************
 * Options:
 * - binding option var
 ***********************************************************************/

// --- bool option

// Bool binding a bool option flag, return pointer
func (co *CliOpts) Bool(name, shorts string, defVal bool, desc string, setFns ...CliOptFn) *bool {
	opt := newOpt(name, desc, defVal, shorts, setFns...)
	opt.flagType = FlagTypeBool
	name = co.checkFlagInfo(opt)

	// binding option to flag.FlagSet
	ptr := co.fSet.Bool(name, opt.DValue().Bool(), opt.Desc)
	opt.flag = co.fSet.Lookup(name)

	return ptr
}

// BoolVar binding a bool option flag
func (co *CliOpts) BoolVar(ptr *bool, opt *CliOpt) { co.boolOpt(ptr, opt) }

// BoolOpt binding a bool option
func (co *CliOpts) BoolOpt(ptr *bool, name, shorts string, defVal bool, desc string, setFns ...CliOptFn) {
	co.boolOpt(ptr, newOpt(name, desc, defVal, shorts, setFns...))
}

// BoolOpt2 binding a bool option, and allow with CliOptFn for config option.
func (co *CliOpts) BoolOpt2(p *bool, nameAndShorts, desc string, setFns ...CliOptFn) {
	co.boolOpt(p, NewOpt(nameAndShorts, desc, false, setFns...))
}

// binding option and shorts
func (co *CliOpts) boolOpt(ptr *bool, opt *CliOpt) {
	opt.flagType = FlagTypeBool
	name := co.checkFlagInfo(opt)
	defVal := opt.DValue().Bool()

	opt.flag = co.fSet.BoolVar(ptr, name, defVal, opt.Desc)
}

// --- float option

// Float64Var binding an float64 option flag
func (co *CliOpts) Float64Var(ptr *float64, opt *CliOpt) { co.float64Opt(ptr, opt) }

// Float64Opt binding a float64 option
func (co *CliOpts) Float64Opt(p *float64, name, shorts string, defVal float64, desc string, setFns ...CliOptFn) {
	co.float64Opt(p, newOpt(name, desc, defVal, shorts, setFns...))
}

func (co *CliOpts) float64Opt(p *float64, opt *CliOpt) {
	opt.flagType = FlagTypeFloat
	name := co.checkFlagInfo(opt)
	defVal := opt.DValue().Float64()

	// use *p as default value
	if defVal == 0 && *p != 0 {
		defVal = *p
	}

	opt.flag = co.fSet.Float64Var(p, name, defVal, opt.Desc)
}

// --- string option

// Str binding a string option flag, return pointer.
//
// - NOTE: default value support from ENV. eg: "${DB_USERNAME}"
func (co *CliOpts) Str(name, shorts string, defVal, desc string, setFns ...CliOptFn) *string {
	opt := newOpt(name, desc, defVal, shorts, setFns...)
	opt.flagType = FlagTypeString
	name = co.checkFlagInfo(opt)
	defVal1 := opt.DValue().String()

	p := co.fSet.String(name, defVal1, opt.Desc)
	opt.flag = co.fSet.Lookup(name)

	return p
}

// StrVar binding an string option flag
//
// - NOTE: default value support from ENV. eg: "${DB_USERNAME}"
func (co *CliOpts) StrVar(p *string, opt *CliOpt) { co.strOpt(p, opt) }

// StringVar binding an string option flag
func (co *CliOpts) StringVar(p *string, opt *CliOpt) { co.strOpt(p, opt) }

// StrOpt binding a string option.
//
// If defValAndDesc only one elem, will as desc message.
//
// - NOTE: default value support from ENV. eg: "${DB_USERNAME}"
func (co *CliOpts) StrOpt(p *string, name, shorts string, defValAndDesc ...string) {
	var defVal, desc string
	if ln := len(defValAndDesc); ln > 0 {
		if ln >= 2 {
			defVal, desc = defValAndDesc[0], defValAndDesc[1]
		} else { // only one as desc
			desc = defValAndDesc[0]
		}
	}

	co.StrOpt2(p, name, desc, func(opt *CliOpt) {
		opt.DefVal = defVal
		opt.Shorts = strutil.Split(shorts, shortSepChar)
	})
}

// StringOpt binding a string option. alias of StrOpt
func (co *CliOpts) StringOpt(p *string, name, shorts string, defValAndDesc ...string) {
	co.StrOpt(p, name, shorts, defValAndDesc...)
}

// StrOpt2 binding a string option, and allow with CliOptFn for config option.
//
// - NOTE: default value support from ENV. eg: "${DB_USERNAME}"
func (co *CliOpts) StrOpt2(p *string, nameAndShorts, desc string, setFns ...CliOptFn) {
	co.strOpt(p, NewOpt(nameAndShorts, desc, "", setFns...))
}

// StringOpt2 binding a string option, alias of StrOpt2.
func (co *CliOpts) StringOpt2(p *string, nameAndShorts, desc string, setFns ...CliOptFn) {
	co.strOpt(p, NewOpt(nameAndShorts, desc, "", setFns...))
}

// binding option and shorts
func (co *CliOpts) strOpt(p *string, opt *CliOpt) {
	// use *p as default value only when no default is configured
	if *p != "" && opt.DValue().String() == "" {
		opt.DefVal = *p
		opt.defVal = nil
	}

	opt.flagType = FlagTypeString
	name := co.checkFlagInfo(opt)
	defVal := opt.DValue().String()

	opt.flag = co.fSet.StringVar(p, name, defVal, opt.Desc)
}

// --- intX option

// Int binding an int option flag, return pointer
func (co *CliOpts) Int(name, shorts string, defVal int, desc string, setFns ...CliOptFn) *int {
	opt := newOpt(name, desc, defVal, shorts, setFns...)
	opt.flagType = FlagTypeInt
	name = co.checkFlagInfo(opt)

	ptr := co.fSet.Int(name, opt.DValue().Int(), opt.Desc)
	opt.flag = co.fSet.Lookup(name)

	return ptr
}

// IntVar binding an int option flag
func (co *CliOpts) IntVar(p *int, opt *CliOpt) { co.intOpt(p, opt) }

// IntOpt binding an int option
func (co *CliOpts) IntOpt(p *int, name, shorts string, defVal int, desc string, setFns ...CliOptFn) {
	co.intOpt(p, newOpt(name, desc, defVal, shorts, setFns...))
}

// IntOpt2 binding an int option and with config func.
func (co *CliOpts) IntOpt2(p *int, nameAndShorts, desc string, setFns ...CliOptFn) {
	opt := newOpt(nameAndShorts, desc, 0, "")
	co.intOpt(p, opt.WithOptFns(setFns...))
}

func (co *CliOpts) intOpt(ptr *int, opt *CliOpt) {
	opt.flagType = FlagTypeInt
	name := co.checkFlagInfo(opt)
	defVal := opt.DValue().Int()

	// use *p as default value
	if defVal == 0 && *ptr != 0 {
		defVal = *ptr
	}

	opt.flag = co.fSet.IntVar(ptr, name, defVal, opt.Desc)
}

// Int64 binding an int64 option flag, return pointer
func (co *CliOpts) Int64(name, shorts string, defVal int64, desc string, setFns ...CliOptFn) *int64 {
	opt := newOpt(name, desc, defVal, shorts, setFns...)
	opt.flagType = FlagTypeInt
	name = co.checkFlagInfo(opt)

	p := co.fSet.Int64(name, opt.int64Default(), opt.Desc)
	opt.flag = co.fSet.Lookup(name)
	return p
}

// Int64Var binding an int64 option flag
func (co *CliOpts) Int64Var(ptr *int64, opt *CliOpt) { co.int64Opt(ptr, opt) }

// Int64Opt binding an int64 option
func (co *CliOpts) Int64Opt(ptr *int64, name, shorts string, defValue int64, desc string, setFns ...CliOptFn) {
	co.int64Opt(ptr, newOpt(name, desc, defValue, shorts, setFns...))
}

func (co *CliOpts) int64Opt(ptr *int64, opt *CliOpt) {
	opt.flagType = FlagTypeInt
	name := co.checkFlagInfo(opt)
	defVal := opt.int64Default()

	// use *p as default value
	if defVal == 0 && *ptr != 0 {
		defVal = *ptr
	}

	opt.flag = co.fSet.Int64Var(ptr, name, defVal, opt.Desc)
}

// --- uintX option

// Uint binding an int option flag, return pointer
func (co *CliOpts) Uint(name, shorts string, defVal uint, desc string, setFns ...CliOptFn) *uint {
	opt := newOpt(name, desc, defVal, shorts, setFns...)
	opt.flagType = FlagTypeInt
	name = co.checkFlagInfo(opt)

	ptr := co.fSet.Uint(name, opt.uintDefault(), opt.Desc)
	opt.flag = co.fSet.Lookup(name)

	return ptr
}

// UintVar binding an uint option flag
func (co *CliOpts) UintVar(ptr *uint, opt *CliOpt) { co.uintOpt(ptr, opt) }

// UintOpt binding an uint option
func (co *CliOpts) UintOpt(ptr *uint, name, shorts string, defValue uint, desc string, setFns ...CliOptFn) {
	co.uintOpt(ptr, newOpt(name, desc, defValue, shorts, setFns...))
}

func (co *CliOpts) uintOpt(ptr *uint, opt *CliOpt) {
	opt.flagType = FlagTypeInt
	name := co.checkFlagInfo(opt)
	defVal := opt.uintDefault()

	// use *ptr as default value
	if defVal == 0 && *ptr != 0 {
		defVal = *ptr
	}

	opt.flag = co.fSet.UintVar(ptr, name, defVal, opt.Desc)
}

// Uint64 binding an int option flag, return pointer
func (co *CliOpts) Uint64(name, shorts string, defVal uint64, desc string, setFns ...CliOptFn) *uint64 {
	opt := newOpt(name, desc, defVal, shorts, setFns...)
	opt.flagType = FlagTypeInt
	name = co.checkFlagInfo(opt)

	ptr := co.fSet.Uint64(name, opt.unsignedDefault(), opt.Desc)
	opt.flag = co.fSet.Lookup(name)

	return ptr
}

// Uint64Var binding an uint option flag
func (co *CliOpts) Uint64Var(ptr *uint64, opt *CliOpt) { co.uint64Opt(ptr, opt) }

// Uint64Opt binding an uint64 option
func (co *CliOpts) Uint64Opt(ptr *uint64, name, shorts string, defVal uint64, desc string, setFns ...CliOptFn) {
	co.uint64Opt(ptr, newOpt(name, desc, defVal, shorts, setFns...))
}

// binding option and shorts
func (co *CliOpts) uint64Opt(ptr *uint64, opt *CliOpt) {
	opt.flagType = FlagTypeInt
	name := co.checkFlagInfo(opt)
	defVal := opt.unsignedDefault()

	// use *ptr as default value
	if defVal == 0 && *ptr != 0 {
		defVal = *ptr
	}

	opt.flag = co.fSet.Uint64Var(ptr, name, defVal, opt.Desc)
}

// int64Default resolves integer strings before the legacy numeric conversion, and
// follows the same rules as the unsigned path: an integer string that does not fit
// in an int64 becomes 0 instead of wrapping around, and a decimal string truncates
// like a float default does.
func (m *CliOpt) int64Default() int64 {
	value, ok := m.DefVal.(string)
	if !ok {
		return m.DValue().Int64()
	}

	value = strings.TrimSpace(value)
	if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
		return parsed
	} else if errors.Is(err, strconv.ErrRange) {
		return 0
	}

	if strutil.IsNumeric(value) {
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0
		}
		return signedFloatDefault(parsed)
	}

	return m.DValue().Int64()
}

// signedFloatDefault truncates a float default, and reports 0 when the value does
// not fit in an int64.
func signedFloatDefault(value float64) int64 {
	if value >= -0x1p63 && value < 0x1p63 {
		return int64(value)
	}
	return 0
}

// unsignedDefault resolves nonnegative numbers without a signed intermediate.
func (m *CliOpt) unsignedDefault() uint64 {
	switch value := m.DefVal.(type) {
	case uint:
		return uint64(value)
	case uint64:
		return value
	case float32:
		if value < 0 {
			break
		}
		return unsignedFloatDefault(float64(value))
	case float64:
		if value < 0 {
			break
		}
		return unsignedFloatDefault(value)
	case string:
		value = strings.TrimSpace(value)
		if parsed, err := strconv.ParseUint(strings.TrimPrefix(value, "+"), 10, 64); err == nil {
			return parsed
		} else if errors.Is(err, strconv.ErrRange) {
			return 0
		}
		if strutil.IsNumeric(value) && !strings.HasPrefix(value, "-") {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return 0
			}
			// truncate, as a float default does: the same number written as a
			// string and as a float must give the same option default.
			return unsignedFloatDefault(parsed)
		}
	}
	return uint64(m.int64Default())
}

func unsignedFloatDefault(value float64) uint64 {
	if value >= 0 && value < 0x1p64 {
		return uint64(value)
	}
	return 0
}

func (m *CliOpt) uintDefault() uint {
	if value, ok := m.DefVal.(*int); ok {
		if value == nil {
			return 0
		}
		return uint(*value)
	}
	// Preserve the legacy negative-default conversion at native width.
	if strings.HasPrefix(strings.TrimSpace(m.DValue().String()), "-") {
		return uint(m.DValue().Int())
	}
	value := m.unsignedDefault()
	if value > math.MaxUint {
		return 0
	}
	return uint(value)
}

// DurationOpt binding a duration option
func (co *CliOpts) DurationOpt(ptr *time.Duration, name, shorts string, defVal time.Duration, desc string, setFns ...CliOptFn) {
	co.durationOpt(ptr, newOpt(name, desc, defVal, shorts, setFns...))
}

// DurationOpt2 binding a duration option and with config func.
func (co *CliOpts) DurationOpt2(ptr *time.Duration, nameAndShorts, desc string, setFns ...CliOptFn) {
	co.durationOpt(ptr, newOpt(nameAndShorts, desc, 0, "").WithOptFns(setFns...))
}

// DurationVar binding a duration option
func (co *CliOpts) DurationVar(ptr *time.Duration, opt *CliOpt) { co.durationOpt(ptr, opt) }

func (co *CliOpts) durationOpt(ptr *time.Duration, opt *CliOpt) {
	opt.flagType = FlagTypeDur
	name := co.checkFlagInfo(opt)
	defVal := opt.durationDefault()

	// use *ptr as default value
	if defVal == 0 && *ptr != 0 {
		defVal = *ptr
	}

	opt.flag = co.fSet.DurationVar(ptr, name, defVal, opt.Desc)
}

// durationDefault also reads a duration string, eg: "5s". A bare number is nanoseconds.
func (m *CliOpt) durationDefault() time.Duration {
	if value, ok := m.DefVal.(string); ok {
		if parsed, err := time.ParseDuration(strings.TrimSpace(value)); err == nil {
			return parsed
		}
	}
	return time.Duration(m.int64Default())
}

// FuncOptFn func option flag func type
type FuncOptFn func(string) error

// FuncOpt binding a func option flag
//
// Usage:
//
//	cmd.FuncOpt("name", "description ...", func(s string) error {
//		// do something ...
//		return nil
//	})
func (co *CliOpts) FuncOpt(nameAndShorts, desc string, fn FuncOptFn, setFns ...CliOptFn) {
	opt := NewOpt(nameAndShorts, desc, nil, setFns...)
	opt.flagType = FlagTypeFunc
	name := co.checkFlagInfo(opt)

	opt.flag = co.fSet.Func(name, opt.Desc, fn)
}

// Var binding an custom var option flag
func (co *CliOpts) Var(ptr flag.Value, opt *CliOpt) { co.varOpt(ptr, opt) }

// VarOpt binding a custom var option
//
// Usage:
//
//	var names gcli.Strings
//	cmd.VarOpt(&names, "tables", "t", "description ...")
func (co *CliOpts) VarOpt(v flag.Value, name, shorts, desc string, setFns ...CliOptFn) {
	co.varOpt(v, newOpt(name, desc, nil, shorts, setFns...))
}

// VarOpt2 binding an int option and with config func.
func (co *CliOpts) VarOpt2(v flag.Value, nameAndShorts, desc string, setFns ...CliOptFn) {
	co.varOpt(v, NewOpt(nameAndShorts, desc, nil, setFns...))
}

// binding option and shorts
func (co *CliOpts) varOpt(v flag.Value, opt *CliOpt) {
	opt.flagType = FlagTypeVar
	name := co.checkFlagInfo(opt)
	opt.flag = co.fSet.Var(v, name, opt.Desc)
}

// check flag option name and short-names
func (co *CliOpts) checkFlagInfo(opt *CliOpt) string {
	// check flag name
	name := opt.initCheck()
	if _, ok := co.opts[name]; ok {
		// co.name 由 gcli.Command 注入(命令全路径), 带上它便于定位是哪个命令重复绑定
		if co.name != "" {
			panicf("redefined option flag '%s' in command '%s'", name, co.name)
		}
		panicf("redefined option flag '%s'", name)
	}
	if n, ok := co.shorts[name]; ok {
		panicf("option name '%s' has been used as a short name by option '%s'", name, n)
	}

	// NOTICE: must init some required fields
	if co.names == nil {
		co.names = map[string]int{}
		co.opts = map[string]*CliOpt{}
		co.InitFlagSet()
	}

	// is a short name
	helpLen := opt.helpNameLen()
	// fix: must exclude Hidden option
	if !opt.Hidden {
		// +6: type placeholder width
		co.optMaxLen = mathutil.MaxInt(co.optMaxLen, helpLen+6)
	}

	// check short names
	co.checkShortNames(name, opt.Shorts)

	// update name length
	co.names[name] = helpLen
	// storage opt and name
	co.opts[name] = opt
	// record option category in insertion order, for grouped help
	co.recordOptCategory(opt.Category, name)
	return name
}

// record option category name in insertion order, append the option name to it.
func (co *CliOpts) recordOptCategory(cat, optName string) {
	for i := range co.categories {
		if co.categories[i].Name == cat {
			co.categories[i].OptNames = append(co.categories[i].OptNames, optName)
			return
		}
	}
	co.categories = append(co.categories, OptCategory{Name: cat, OptNames: []string{optName}})
}

// hasOptCategory reports whether any named(non-default) option category exists.
func (co *CliOpts) hasOptCategory() bool {
	for _, c := range co.categories {
		if c.Name != "" {
			return true
		}
	}
	return false
}

// OptCategories get all option categories in insertion order.
func (co *CliOpts) OptCategories() []OptCategory { return co.categories }

// check short names
func (co *CliOpts) checkShortNames(name string, shorts []string) {
	if len(shorts) == 0 {
		return
	}

	co.hasShort = true
	if co.shorts == nil {
		co.shorts = map[string]string{}
	}

	for _, short := range shorts {
		if name == short {
			panicf("short name '%s' has been used as the current option name", short)
		}

		if _, ok := co.names[short]; ok {
			panicf("short name '%s' has been used as an option name", short)
		}

		if n, ok := co.shorts[short]; ok {
			panicf("short name '%s' has been used by option '%s'", short, n)
		}

		// storage short name
		co.shorts[short] = name
	}

	// copy to fSet
	co.fSet.shorts = co.shorts
}

/***********************************************************************
 * Options parse
 ***********************************************************************/

// ParseOpts parse options from input args
func (co *CliOpts) ParseOpts(args []string) (err error) {
	// parse options
	if err = co.fSet.Parse(args); err != nil {
		return
	}
	return co.validateAll()
}

// validateAll runs Validate for all options after parsed. single source of
// truth for both ParseOpts and Parser.Parse.
func (co *CliOpts) validateAll() error {
	for name, opt := range co.opts {
		fItem := co.fSet.Lookup(name)
		if err := opt.Validate(fItem.Value.String()); err != nil {
			return err
		}
	}
	return nil
}

/***********************************************************************
 * Options:
 * - helper methods
 ***********************************************************************/

// IterAll Iteration all flag options with metadata
func (co *CliOpts) IterAll(fn func(f *flag.Flag, opt *CliOpt)) {
	co.fSet.VisitAll(func(f *flag.Flag) {
		if _, ok := co.opts[f.Name]; ok {
			fn(f, co.opts[f.Name])
		}
	})
}

// ShortNames get all short-names of the option
func (co *CliOpts) ShortNames(name string) (ss []string) {
	if opt, ok := co.opts[name]; ok {
		ss = opt.Shorts
	}
	return
}

// IsShortOpt alias of the IsShortcut()
func (co *CliOpts) IsShortOpt(short string) bool { return co.IsShortName(short) }

// IsShortName check it is a shortcut name
func (co *CliOpts) IsShortName(short string) bool {
	_, ok := co.shorts[short]
	return ok
}

// IsOption check it is an option name
func (co *CliOpts) IsOption(name string) bool { return co.HasOption(name) }

// HasOption check it is an option name
func (co *CliOpts) HasOption(name string) bool {
	_, ok := co.names[name]
	return ok
}

// LookupFlag get Flag by name
func (co *CliOpts) LookupFlag(name string) *Flag { return co.fSet.Lookup(name) }

// Opt get CliOpt by name
func (co *CliOpts) Opt(name string) *CliOpt { return co.opts[name] }

// Opts get all flag options
func (co *CliOpts) Opts() map[string]*CliOpt { return co.opts }

/***********************************************************************
 * flag options metadata
 ***********************************************************************/

// CliOptFn opt config func type
type CliOptFn func(opt *CliOpt)

// WithRequired setting for option
func WithRequired() CliOptFn {
	return func(opt *CliOpt) { opt.Required = true }
}

// WithDefault value setting for option.
//
// - allow set default value from ENV var.
func WithDefault(defVal any) CliOptFn {
	return func(opt *CliOpt) { opt.DefVal = defVal }
}

// WithShorts setting for option
func WithShorts(shorts ...string) CliOptFn {
	return func(opt *CliOpt) { opt.Shorts = shorts }
}

// WithShortcut setting for option, multi shortcut use comma separated
func WithShortcut(shortcut string) CliOptFn {
	return func(opt *CliOpt) { opt.Shorts = strutil.Split(shortcut, shortSepChar) }
}

// WithCollector setting for option. see CliOpt.Collector
func WithCollector(fn func() (string, error)) CliOptFn {
	return func(opt *CliOpt) { opt.Collector = fn }
}

// WithQuestion setting for option. see CliOpt.Question
func WithQuestion(q string) CliOptFn {
	return func(opt *CliOpt) { opt.Question = q }
}

// WithHandler setting for option. see CliOpt.Handler
func WithHandler(fn func(val string) error) CliOptFn {
	return func(opt *CliOpt) { opt.Handler = fn }
}

// WithValidator setting for option. see CliOpt.Validator
func WithValidator(fn func(val string) error) CliOptFn {
	return func(opt *CliOpt) { opt.Validator = fn }
}

// WithCategory setting for option. see CliOpt.Category
func WithCategory(name string) CliOptFn {
	return func(opt *CliOpt) { opt.Category = name }
}

// WithChoices setting candidate values for option. see CliOpt.Choices
func WithChoices(choices ...string) CliOptFn {
	return func(opt *CliOpt) { opt.Choices = choices }
}

// CliOpt define for a flag option
type CliOpt struct {
	// go flag value
	flag *Flag
	// flag type name. eg: bool, string, int, float, var, func
	flagType string
	// Name of flag and description
	Name, Desc string
	// Shorts shorthand/alias names. eg: ["o", "a"]
	Shorts []string

	// --- default value ---

	// default value for the flag option
	//
	// - NOTE: support set from ENV. eg: "${DB_USERNAME}"
	DefVal any
	// wrapped the default value
	defVal *structs.Value
	// ENV var name for the default value. for help message
	defEnvVar string

	// --- advanced settings ---

	// Hidden the option on help panel
	Hidden bool
	// Required mark the option is required
	Required bool
	// Collector hook. Custom value collector will call on not input value.
	Collector func() (string, error)
	// Validator support custom validate the option flag value.
	Validator func(val string) error
	// Handler callback hook. will call it after the flag value is set. like flag.Func
	Handler func(val string) error
	// Category name for the option. used for grouped display on help.
	Category string
	// Choices candidate values for the option. used for shell completion(value candidates).
	Choices []string
	// Question interactive question for collect value when the option value is empty.
	// it will build a built-in default Collector based on this question.
	//
	// NOTE: Collector has higher priority than Question.
	Question string
}

// TakesValue reports whether the option consumes a value(ie. is not a bool flag).
// useful for shell completion to decide value-completion vs command-completion.
func (m *CliOpt) TakesValue() bool { return m.flagType != FlagTypeBool }

// TypeName get the flag type name. eg: bool, string, int, float, var, func
// 公开已有的私有 flagType 字段, 供文档生成等场景读取选项类型。
func (m *CliOpt) TypeName() string { return m.flagType }

// NewOpt quick create an CliOpt instance
func NewOpt(nameAndShorts, desc string, defVal any, setFns ...CliOptFn) *CliOpt {
	return newOpt(nameAndShorts, desc, defVal, "", setFns...)
}

// newOpt quick create an CliOpt instance
func newOpt(nameAndShorts, desc string, defVal any, shortcut string, setFns ...CliOptFn) *CliOpt {
	co := &CliOpt{
		Name: nameAndShorts,
		Desc: desc,
		// other info
		DefVal: defVal,
		Shorts: strutil.Split(shortcut, shortSepChar),
	}
	return co.WithOptFns(setFns...)
}

// WithOptFns set for current option
func (m *CliOpt) WithOptFns(fns ...CliOptFn) *CliOpt {
	for _, fn := range fns {
		fn(m)
	}
	return m
}

// init and check current option
func (m *CliOpt) initCheck() string {
	// feat: support add shorts by option name. eg: "name,n"
	if strings.ContainsRune(m.Name, shortSepRune) {
		ss := strings.Split(m.Name, shortSepChar)
		m.Name = ss[0]
		m.Shorts = append(m.Shorts, ss[1:]...)
	}

	// feat: support set default value from ENV.eg: "${DB_USERNAME}"
	if m.DefVal != nil {
		defStr, ok := m.DefVal.(string)
		if ok && defStr != "" && defStr[0] == '$' {
			m.DefVal = envutil.ParseEnvValue(defStr)
			m.defEnvVar = defStr
			m.defVal = nil // reset
		}
	}

	if m.Desc != "" {
		desc := strings.Trim(m.Desc, "; ")
		if strings.ContainsRune(desc, ';') {
			// format: desc;required
			parts := strutil.SplitNTrimmed(desc, ";", 2)
			if ln := len(parts); ln > 1 {
				bl, err := strutil.Bool(parts[1])
				if err == nil && bl {
					desc = parts[0]
					m.Required = true
				}
			}
		}

		m.Desc = desc
	}

	// filter shorts
	if len(m.Shorts) > 0 {
		m.Shorts = cflag.FilterNames(m.Shorts)
	}
	return m.goodName()
}

// good name of the flag
func (m *CliOpt) goodName() string {
	name := strings.Trim(m.Name, "- ")
	if name == "" {
		panicf("option flag name cannot be empty")
	}

	if !helper.IsGoodName(name) {
		panicf("option flag name '%s' is invalid, must match: %s", name, helper.RegGoodName)
	}

	// update self name
	m.Name = name
	return name
}

// Shorts2String join shorts to a string
func (m *CliOpt) Shorts2String(sep ...string) string { return m.ShortsString(sep...) }

// ShortsString join shorts to a string
func (m *CliOpt) ShortsString(sep ...string) string {
	if len(m.Shorts) == 0 {
		return ""
	}
	return strings.Join(m.Shorts, sepStr(sep))
}

// HelpName for show help
func (m *CliOpt) HelpName() string {
	return cflag.AddPrefixes(m.Name, m.Shorts)
}

func (m *CliOpt) helpNameLen() int { return len(m.HelpName()) }
func (m *CliOpt) valIsEmpty(val string) bool {
	if m.flagType == FlagTypeBool || m.flagType == FlagTypeFunc {
		return false
	}

	if m.flagType == FlagTypeInt {
		return val == "0"
	}
	if m.flagType == FlagTypeFloat {
		// strconv.FormatFloat formats a zero float as "0", not "0.0".
		return val == "0" || val == "0.0"
	}
	if m.flagType == FlagTypeDur {
		// time.Duration.String formats a zero duration as "0s", not "".
		return val == "0s"
	}
	return val == ""
}

// Validate the binding value after parsed
func (m *CliOpt) Validate(val string) error {
	valEmpty := m.valIsEmpty(val)

	// feat: call custom value collector OR built-in question collector on empty value
	if valEmpty {
		collector := m.Collector
		// build a built-in default collector based on Question
		if collector == nil && m.Question != "" {
			collector = func() (string, error) { return cliutil.ReadLine(m.Question) }
		}
		if collector != nil {
			valNew, err := collector()
			// set new value
			if err == nil && val != valNew {
				err = m.flag.Value.Set(valNew)
			}
			if err != nil {
				return err
			}
			val = valNew
			// Check the parsed value (e.g. "0ms" becomes "0s"), but keep
			// the collected text for the validator and handler.
			valEmpty = m.IsEmpty()
		}
	}

	// check required
	if m.Required && valEmpty {
		return fmt.Errorf("option '%s' is required", m.Name)
	}

	if m.flag != nil {
		// if is func type option, skip validate
		if _, ok := m.flag.Value.(*funcValue); ok {
			return nil
		}
	}

	// call user custom value validator
	if m.Validator != nil {
		if err := m.Validator(val); err != nil {
			return fmt.Errorf("option '%s': %s", m.Name, err.Error())
		}
	}

	// feat: call user custom handler for the option.
	if m.Handler != nil && val != "" {
		return m.Handler(val)
	}
	return nil
}

// Flag get raw flag.Flag
func (m *CliOpt) Flag() *Flag { return m.flag }

// IsEmpty reports whether the option's current value is empty, type-aware.
// eg: int "0" / float "0.0" / duration "0s" / string "" are empty; bool/func never empty.
func (m *CliOpt) IsEmpty() bool {
	if m.flag == nil {
		return true
	}
	return m.valIsEmpty(m.flag.Value.String())
}

// Value get raw value flag.Value
func (m *CliOpt) Value() Value { return m.flag.Value }

// DValue get wrapper the default value
func (m *CliOpt) DValue() *structs.Value {
	if m.defVal == nil {
		m.defVal = &structs.Value{V: m.DefVal}
	}
	return m.defVal
}

// DefaultText returns the safe default value text for help or docs.
func (m *CliOpt) DefaultText() string {
	if m.defEnvVar != "" {
		return m.defEnvVar
	}
	if m.flag != nil {
		return m.flag.DefValue
	}
	return m.DValue().String()
}

func (m *CliOpt) defaultPlaceholder(realDefVal any) string {
	// env value, show env name
	if m.defEnvVar != "" {
		return m.defEnvVar
	}
	return fmt.Sprint(realDefVal)
}
