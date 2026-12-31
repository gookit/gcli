package gcli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/gookit/gcli/v3/gevent"
	"github.com/gookit/gcli/v3/gflag"
	"github.com/gookit/goutil/x/assert"
)

// white-box test: findCommandName 现为无副作用纯函数，逐分支覆盖。
func TestApp_findCommandName_pure(t *testing.T) {
	is := assert.New(t)

	app := NewApp(func(a *App) { a.ExitOnEnd = false })
	app.Add(NewCommand("top", "top desc", func(c *Command) {
		c.AddSubs(NewCommand("sub", "sub desc"))
	}))
	app.AddAliases("top", "tp")

	t.Run("founded normal", func(t *testing.T) {
		fc := app.findCommandName([]string{"top", "-a", "x"})
		is.Eq(Founded, fc.state)
		is.Eq("top", fc.name)
		is.Eq("top", fc.raw)
		is.Eq([]string{"-a", "x"}, fc.args)
	})

	t.Run("founded via alias", func(t *testing.T) {
		fc := app.findCommandName([]string{"tp", "arg"})
		is.Eq(Founded, fc.state)
		is.Eq("top", fc.name)
		is.Eq("tp", fc.raw)
		is.Eq([]string{"arg"}, fc.args)
	})

	t.Run("founded via command-ID expands sub into args", func(t *testing.T) {
		fc := app.findCommandName([]string{"top:sub", "x"})
		is.Eq(Founded, fc.state)
		is.Eq("top", fc.name)
		is.Eq("top:sub", fc.raw)
		is.Eq([]string{"sub", "x"}, fc.args)
	})

	t.Run("notfound option", func(t *testing.T) {
		fc := app.findCommandName([]string{"-h"})
		is.Eq(NotFound, fc.state)
		is.Eq("", fc.name)
		is.Eq("", fc.raw)
	})

	t.Run("notfound unknown name", func(t *testing.T) {
		fc := app.findCommandName([]string{"nope", "x"})
		is.Eq(NotFound, fc.state)
		is.Eq("nope", fc.name)
		is.Eq("nope", fc.raw)
		is.Eq([]string{"x"}, fc.args)
	})

	t.Run("founded via default command on empty args", func(t *testing.T) {
		app.SetDefaultCommand("top")
		fc := app.findCommandName(nil)
		is.Eq(Founded, fc.state)
		is.Eq("top", fc.name)
		is.Empty(fc.args)
		app.SetDefaultCommand("")
	})

	t.Run("notfound empty on empty args without default", func(t *testing.T) {
		fc := app.findCommandName(nil)
		is.Eq(NotFound, fc.state)
		is.Eq("", fc.name)
	})

	// 关键：上述调用不应改动 app 状态(无副作用)
	is.Empty(app.args)
	is.Eq("", app.inputName)
}

// newCompletionApp 构造一个用于补全测试的应用夹具:
//   - 顶层命令: build(别名 b)、run、help 为内置;
//   - build 含子命令 module(别名 mod) 与选项 --output/-o、--verbose/-v、
//     带候选值的 --format/-f、bool 选项 --force/-F;
//   - run 含选项 --name/-n。
func newCompletionApp() *App {
	app := NewApp(func(a *App) { a.ExitOnEnd = false })

	build := NewCommand("build", "build desc", func(c *Command) {
		var out, verbose, format string
		var force bool
		c.StrOpt(&out, "output", "o", "the output dir")
		c.StrOpt(&verbose, "verbose", "v", "verbose mode")
		// 带候选值的取值型选项, 用于选项值补全
		c.StrOpt2(&format, "format,f", "output format", gflag.WithChoices("json", "yaml", "text"))
		// bool 选项: 不取值, 其后补全应落到子命令
		c.BoolOpt(&force, "force", "F", false, "force build")

		c.AddSubs(NewCommand("module", "module desc", func(sc *Command) {
			sc.Aliases = []string{"mod"}
		}))
	})
	app.Add(build)
	app.AddAliases("build", "b")

	run := NewCommand("run", "run desc", func(c *Command) {
		var name string
		c.StrOpt(&name, "name", "n", "the name")
	})
	app.Add(run)

	return app
}

func TestApp_resolveCompletion(t *testing.T) {
	is := assert.New(t)
	app := newCompletionApp()

	t.Run("top level on empty words", func(t *testing.T) {
		got := app.resolveCompletion(nil)
		// 顶层命令名 + 别名 + help, 去重排序
		is.Eq([]string{"b", "build", "help", "run"}, got)
	})

	t.Run("top level prefix filter", func(t *testing.T) {
		got := app.resolveCompletion([]string{"b"})
		// 前缀 b: 命中 b、build
		is.Eq([]string{"b", "build"}, got)
	})

	t.Run("sub commands of a command", func(t *testing.T) {
		got := app.resolveCompletion([]string{"build", ""})
		// build 的子命令名 + 子命令别名
		is.Eq([]string{"mod", "module"}, got)
	})

	t.Run("sub commands prefix filter", func(t *testing.T) {
		got := app.resolveCompletion([]string{"build", "mod"})
		is.Eq([]string{"mod", "module"}, got)
	})

	t.Run("option names when cur is dash", func(t *testing.T) {
		got := app.resolveCompletion([]string{"build", "-"})
		// build 的选项: 长选项 + 短选项(顶层全局选项不参与命令级补全)
		is.Contains(got, "--output")
		is.Contains(got, "-o")
		is.Contains(got, "--verbose")
		is.Contains(got, "-v")
	})

	t.Run("option names with long prefix", func(t *testing.T) {
		got := app.resolveCompletion([]string{"build", "--o"})
		is.Eq([]string{"--output"}, got)
	})

	t.Run("alias resolves then drill down", func(t *testing.T) {
		// 顶层别名 b -> build, 应能下钻并产出 build 的子命令
		got := app.resolveCompletion([]string{"b", ""})
		is.Eq([]string{"mod", "module"}, got)
	})

	t.Run("sub command alias options", func(t *testing.T) {
		// build mod -> build module, mod 别名解析后定位到 module 节点(无子命令、无选项)
		got := app.resolveCompletion([]string{"build", "mod", ""})
		is.Empty(got)
	})

	t.Run("stop after unknown word", func(t *testing.T) {
		// arg 不是命令(视为参数), 上下文停留在 build, cur 为空 -> 仍补全 build 子命令
		got := app.resolveCompletion([]string{"build", "arg", ""})
		is.Eq([]string{"mod", "module"}, got)
	})

	t.Run("option words are skipped on locating", func(t *testing.T) {
		// 中间的选项词 -o val 在定位时被跳过(注意: -o 跳过, val 视为参数会停止下钻),
		// 这里用纯选项词验证跳过逻辑: build --verbose -> 仍在 build, 补全选项
		got := app.resolveCompletion([]string{"build", "--verbose", "-"})
		is.Contains(got, "--output")
		is.Contains(got, "--verbose")
	})

	t.Run("run command options", func(t *testing.T) {
		got := app.resolveCompletion([]string{"run", "-"})
		is.Contains(got, "--name")
		is.Contains(got, "-n")
	})

	t.Run("hidden global option excluded", func(t *testing.T) {
		// 顶层选项补全: 可见全局选项可补全, 但隐藏的内部选项 --in-completion 不应出现
		got := app.resolveCompletion([]string{"-"})
		is.Contains(got, "--help")
		is.Contains(got, "--gen-completion")
		is.NotContains(got, "--in-completion")
	})

	t.Run("option value choices", func(t *testing.T) {
		// build --format <cur> -> 补全该选项的候选值(去重排序)
		got := app.resolveCompletion([]string{"build", "--format", ""})
		is.Eq([]string{"json", "text", "yaml"}, got)
	})

	t.Run("option value choices prefix", func(t *testing.T) {
		got := app.resolveCompletion([]string{"build", "--format", "j"})
		is.Eq([]string{"json"}, got)
	})

	t.Run("option value choices via short", func(t *testing.T) {
		// 短名 -f 同样解析到 --format 并补全候选值
		got := app.resolveCompletion([]string{"build", "-f", ""})
		is.Eq([]string{"json", "text", "yaml"}, got)
	})

	t.Run("value option without choices returns empty", func(t *testing.T) {
		// --output 取值但无 Choices: 返回空(交给 shell 文件名补全), 不落到子命令
		got := app.resolveCompletion([]string{"build", "--output", ""})
		is.Empty(got)
	})

	t.Run("bool option falls through to subcommands", func(t *testing.T) {
		// --force 是 bool(不取值), 其后应补全 build 的子命令
		got := app.resolveCompletion([]string{"build", "--force", ""})
		is.Eq([]string{"mod", "module"}, got)
	})
}

// captureStdout 捕获 fn 执行期间写入 os.Stdout 的内容(showAutoCompletion 用 fmt.Println 直接写 stdout)。
func captureStdout(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = old

	out, _ := io.ReadAll(r)
	return string(out)
}

// TestApp_completionMode_suppressHooks 验证补全模式静默: 当本次运行是补全请求时,
// 用户 init 钩子(OnAppInitAfter)不被触发, 且 stdout 只剩候选, 不含钩子里的噪声输出。
//
// 注意: initialize() 常由首个 Add() 触发(早于 Run), 因此真实判定来自 os.Args。
// 这里临时改写 os.Args 以忠实复现真实执行路径(钩子在 NewApp config 中注册、Add 触发 init)。
func TestApp_completionMode_suppressHooks(t *testing.T) {
	is := assert.New(t)

	const noise = "init app event app.init.after"
	hookFired := false

	// 临时改写 os.Args 模拟真实补全请求: bin --in-completion build ""
	oldArgs := os.Args
	os.Args = []string{"app", "--in-completion", "build", ""}
	defer func() { os.Args = oldArgs }()
	// Run 会改写包级 gOpts 单例, 用例结束后重置避免污染其他用例
	defer ResetGOpts()

	// 在 NewApp 的 config 函数里注册钩子(早于 Add 触发的 initialize)
	app := NewApp(func(a *App) {
		a.ExitOnEnd = false
		a.On(gevent.OnAppInitAfter, func(_ *HookCtx) bool {
			hookFired = true
			fmt.Println(noise) // 钩子里的噪声输出, 委托式脚本会误解析
			return false
		})
	})
	build := NewCommand("build", "build desc", func(c *Command) {
		c.AddSubs(NewCommand("module", "module desc", func(sc *Command) {
			sc.Aliases = []string{"mod"}
		}))
	})
	// Add 会触发 initialize(); 此时应已根据 os.Args 进入 completion 模式, 钩子被抑制
	app.Add(build)

	// 补全请求: 当前正在补全 build 的子命令(末尾空词)
	out := captureStdout(func() {
		app.Run([]string{"--in-completion", "build", ""})
	})

	// ① 钩子未触发(completion 模式下 init 钩子被抑制)
	is.False(hookFired, "OnAppInitAfter hook should NOT fire in completion mode")
	// ② stdout 不含噪声, 只有候选
	is.False(strings.Contains(out, noise), "stdout should not contain hook noise, got: %q", out)
	// ③ 输出包含真实候选(build 的子命令 module/别名 mod)
	is.True(strings.Contains(out, "module"), "stdout should contain candidate 'module', got: %q", out)
}

// TestApp_completionMode_hooksFireNormally 反向验证: 非补全模式下 init 钩子正常触发。
func TestApp_completionMode_hooksFireNormally(t *testing.T) {
	is := assert.New(t)

	// 确保 os.Args 不含补全元选项
	oldArgs := os.Args
	os.Args = []string{"app", "--version"}
	defer func() { os.Args = oldArgs }()
	defer ResetGOpts()

	hookFired := false
	app := NewApp(func(a *App) {
		a.ExitOnEnd = false
		a.On(gevent.OnAppInitAfter, func(_ *HookCtx) bool {
			hookFired = true
			return false
		})
	})
	app.Add(NewCommand("build", "build desc", nil))

	// 普通运行(无补全元选项): 钩子应正常触发
	app.Run([]string{"--version"})
	is.True(hookFired, "OnAppInitAfter hook SHOULD fire in normal mode")
}

// siblings must not share the pathNames array of their parent.
func TestCommand_Path_deepSiblings(t *testing.T) {
	names := []string{"c1", "c2", "c3", "c4", "c5", "c6"}

	root := NewCommand("root", "root desc")
	root.Init()

	parent, path := root, "root"
	for _, name := range names {
		first := NewCommand(name, "first desc")
		second := NewCommand(name+"-other", "second desc")
		parent.Add(first, second)

		assert.Eq(t, path+" "+name, first.Path())
		assert.Eq(t, path+" "+name+"-other", second.Path())
		parent, path = first, path+" "+name
	}
}

func Test_wrapColor2string(t *testing.T) {
	assert.Eq(t, "use <mga>go build</> to build", wrapColor2string("use `go build` to build"))
	assert.Eq(t, "use <mga>a</> or <mga>b</>", wrapColor2string("use `a` or `b`"))
	assert.Eq(t, "a single ` mark", wrapColor2string("a single ` mark"))
	assert.Eq(t, "no code", wrapColor2string("no code"))
}

// the value of an option is neither a command nor the first argument.
func TestApp_resolveCompletion_optionValue(t *testing.T) {
	var cfg, name string
	var debug bool

	app := NewApp(NotExitOnEnd())
	app.On(gevent.OnAppBindOptsAfter, func(ctx *HookCtx) bool {
		ctx.App.Flags().StrOpt(&cfg, "config", "c", "", "the config file")
		ctx.App.Flags().BoolOpt(&debug, "debug", "d", false, "debug mode")
		return false
	})
	app.Add(NewCommand("top", "top desc", func(c *Command) {
		c.StrOpt(&name, "name", "n", "", "the name")
		c.AddSubs(NewCommand("sub", "sub desc"), NewCommand("other", "other desc"))
	}))
	app.Add(NewCommand("clean", "clean desc"))
	app.initialize()

	subs := []string{"other", "sub"}
	for _, words := range [][]string{
		{"top", ""},
		{"--config", "dev.yml", "top", ""},
		{"-c", "dev.yml", "top", ""},
		{"-c", "clean", "top", ""}, // same as a command name
		{"--config=dev.yml", "top", ""},
		{"--debug", "top", ""},
		{"top", "--name", "tom", ""},
		{"top", "--name", "sub", ""},
	} {
		assert.Eq(t, subs, app.resolveCompletion(words), strings.Join(words, " "))
	}

	// the value itself is still left to the shell.
	assert.Empty(t, app.resolveCompletion([]string{"--config", ""}))
}

// newSharedOptsApp 构造带共享(继承)选项与隐藏命令、隐藏选项的补全夹具。
func newSharedOptsApp() *App {
	app := NewApp(func(a *App) { a.ExitOnEnd = false })

	app.Add(NewCommand("git", "git desc", func(c *Command) {
		var dir, format, name, debug string
		c.SharedOpts().StrOpt(&dir, "git-dir", "g", "the git dir")
		c.SharedOpts().StrOpt2(&format, "format", "output format", gflag.WithChoices("json", "yaml"))
		c.StrOpt2(&debug, "debug-only", "internal option", func(opt *CliOpt) { opt.Hidden = true })

		c.AddSubs(
			NewCommand("commit", "commit desc", func(sc *Command) {
				sc.StrOpt(&name, "name", "n", "the name")
			}),
			NewCommand("inner", "inner desc", func(sc *Command) {
				sc.Hidden = true
				sc.Aliases = []string{"in"}
			}),
		)
	}))
	app.Add(NewCommand("secret", "secret desc", func(c *Command) {
		var key string
		c.Hidden = true
		c.Aliases = []string{"sec"}
		c.StrOpt(&key, "key", "", "the key")
	}))

	return app
}

func TestApp_resolveCompletion_sharedOpts(t *testing.T) {
	tests := []struct {
		words, want []string
	}{
		// 共享选项在定义它的命令及其子命令上都可补全
		{[]string{"git", "-"}, []string{"--format", "--git-dir", "-g"}},
		{[]string{"git", "commit", "-"}, []string{"--format", "--git-dir", "--name", "-g", "-n"}},
		// 候选值
		{[]string{"git", "commit", "--format", ""}, []string{"json", "yaml"}},
		{[]string{"git", "--format", "y"}, []string{"yaml"}},
		// 共享选项的值不是子命令
		{[]string{"git", "--git-dir", "commit", ""}, []string{"commit"}},
		{[]string{"git", "-g", "commit", "commit", "--n"}, []string{"--name"}},
	}

	for _, tt := range tests {
		t.Run(strings.Join(tt.words, " "), func(t *testing.T) {
			// 新建 app: 合并共享选项只会执行一次
			assert.Eq(t, tt.want, newSharedOptsApp().resolveCompletion(tt.words))
		})
	}
}

func TestApp_resolveCompletion_hiddenCommands(t *testing.T) {
	app := newSharedOptsApp()

	assert.Eq(t, []string{"git", "help"}, app.resolveCompletion(nil))
	assert.Empty(t, app.resolveCompletion([]string{"sec"}))
	assert.Eq(t, []string{"commit"}, app.resolveCompletion([]string{"git", ""}))
	// 已输入隐藏命令时, 仍可补全它的选项
	assert.Eq(t, []string{"--key"}, app.resolveCompletion([]string{"secret", "--"}))
}

func TestApp_GenStaticCompletionScript_sharedAndHidden(t *testing.T) {
	for _, shell := range []string{BashShell, ZshShell} {
		t.Run(shell, func(t *testing.T) {
			script, err := newSharedOptsApp().GenStaticCompletionScript(shell)
			assert.NoErr(t, err)

			assert.StrContains(t, script, "--git-dir")
			assert.StrContains(t, script, "--format")
			assert.StrContains(t, script, "--key")
			assert.NotContains(t, script, "debug-only")

			if shell == BashShell {
				assert.StrContains(t, script, `commands="git help"`)
			} else {
				assert.StrContains(t, script, "'git[Git desc(alias )]'")
				assert.NotContains(t, script, "Secret desc")
			}
		})
	}
}

// the value can also be joined to the option: --name=val
func TestApp_resolveCompletion_joinedOptionValue(t *testing.T) {
	var env, name string
	var force bool

	app := NewApp(NotExitOnEnd())
	app.Add(NewCommand("build", "build desc", func(c *Command) {
		c.StrOpt2(&env, "env,e", "the env", gflag.WithChoices("dev", "prod", "k=v"))
		c.StrOpt(&name, "name", "n", "", "the name")
		c.BoolOpt(&force, "force", "f", false, "force build")
		c.AddSubs(NewCommand("image", "image desc"))
	}))
	app.initialize()

	for _, tt := range []struct {
		words []string
		want  []string
	}{
		{[]string{"build", "--env="}, []string{"--env=dev", "--env=k=v", "--env=prod"}},
		{[]string{"build", "--env=p"}, []string{"--env=prod"}},
		{[]string{"build", "--env=k="}, []string{"--env=k=v"}},
		{[]string{"build", "-e=d"}, []string{"-e=dev"}},
		{[]string{"build", "--env=none"}, nil},
		{[]string{"build", "--name="}, nil},    // no choices
		{[]string{"build", "--force="}, nil},   // bool option
		{[]string{"build", "--unknown="}, nil}, // not defined
		{[]string{"build", "--env=prod", ""}, []string{"image"}},
	} {
		t.Run(strings.Join(tt.words, " "), func(t *testing.T) {
			assert.Eq(t, tt.want, app.resolveCompletion(tt.words))
		})
	}
}

// bash splits --name=val into three words, and only replaces the text after the "=".
func TestApp_GenCompletionScript_bashJoinedOptionValue(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs bash")
	}
	if _, err := exec.LookPath(BashShell); err != nil {
		t.Skip("needs bash")
	}

	script, err := NewApp().GenCompletionScript(BashShell, "myapp")
	assert.NoErr(t, err)

	for _, tt := range []struct {
		// words is the content of COMP_WORDS, request the words the binary should get.
		words, request, candidates, want string
	}{
		{`myapp build --env =`, "build --env=", "--env=dev --env=prod", "dev prod"},
		{`myapp build --env = p`, "build --env=p", "--env=prod", "prod"},
		{`myapp build --env = k =`, "build --env=k=", "--env=k=v", "v"},
		{`myapp build --env = prod im`, "build --env=prod im", "image", "image"},
		{`myapp build --env p`, "build --env p", "prod", "prod"},
		{`myapp build --en`, "build --en", "--env", "--env"},
		{`myapp bu`, "bu", "build", "build"},
	} {
		t.Run(tt.words, func(t *testing.T) {
			// a function takes the place of the binary
			code := fmt.Sprintf(`myapp() { local IFS=" "; [[ "$*" == "--in-completion %s" ]] && printf '%%s\n' %s; }
%s
COMP_WORDS=(%s); COMP_CWORD=$(( ${#COMP_WORDS[@]} - 1 ))
_complete_for_myapp
echo "${COMPREPLY[*]}"`, tt.request, tt.candidates, script, tt.words)

			out, err := exec.Command(BashShell, "--norc", "-c", code).CombinedOutput()
			assert.NoErr(t, err)
			assert.Eq(t, tt.want, strings.TrimSpace(string(out)))
		})
	}
}
