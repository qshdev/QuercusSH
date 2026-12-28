package main

import (
	"bufio"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func testShell(t *testing.T) *Shell { //never touches the real home
	t.Helper()
	dir := t.TempDir()
	cmds := builtins()
	return &Shell{
		User:        "tester",
		Hostname:    "box",
		configPath:  filepath.Join(dir, "cfg", "quercus.json"),
		historyPath: filepath.Join(dir, "history"),
		commands:    cmds,
		lookup:      indexCommands(cmds),
	}
}

func TestRawWords(t *testing.T) {
	cases := map[string][]string{
		"":                    nil,
		"  ls\t-la ":          {"ls", "-la"},
		`cat "my file.txt" b`: {"cat", "my file.txt", "b"},
		`echo 'a "b" c'`:      {"echo", `a "b" c`},
		`./x "" b`:            {"./x", "", "b"},
		`echo $X *`:           {"echo", "$X", "*"},
	}
	for in, want := range cases {
		if got, err := rawWords(in); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("rawWords(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{`echo "a`, "echo it's", "echo $(ls", "echo ${a"} {
		if _, err := rawWords(in); err == nil {
			t.Errorf("rawWords(%q) must fail", in)
		}
	}
}

func TestWords(t *testing.T) {
	sh := testShell(t)
	dir := inTempDir(t)
	for _, f := range []string{"a.txt", "b c.txt", ".hidden.txt", "-y"} {
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("QSH_T", "x  y*")
	t.Setenv("QSH_EMPTY", "")
	home, _ := os.UserHomeDir()
	sh.status = 7

	cases := map[string][]string{
		"~ ~/x a~":           {home, home + "/x", "a~"},
		`$QSH_T "${QSH_T}z"`: {"x  y*", "x  y*z"},
		`'$QSH_T' "~" "*"`:   {"$QSH_T", "~", "*"},
		`a $QSH_EMPTY ""`:    {"a", ""},
		"$? 5$":              {"7", "5$"},
		"*.txt":              {"a.txt", "b c.txt"},
		".h*":                {".hidden.txt"},
		"*.nope":             {"*.nope"},
		"-*":                 {"." + string(filepath.Separator) + "-y"},
	}
	for in, want := range cases {
		if got, err := sh.words(in); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("words(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
}

func TestAliases(t *testing.T) {
	sh := testShell(t)
	sh.aliases = map[string]string{"ll": "ls -la", "ls": "ls -a", "both": "cd x && ls"}

	cases := map[string]string{
		"ll":           "ls -la",
		"ll docs; ll":  "ls -la docs; ls -la",
		"ls":           "ls -a", //no loop
		"echo ll":      "echo ll",
		`echo "a; ll"`: `echo "a; ll"`,
		"both && pwd":  "cd x && ls && pwd",
	}
	for in, want := range cases {
		if got := sh.addAliases(in); got != want {
			t.Errorf("addAliases(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPromptStatus(t *testing.T) {
	sh := testShell(t)
	if p := sh.prompt(); strings.Contains(p, RED) {
		t.Errorf("0 must be hidden: %q", p)
	}
	sh.status = 2
	if p := sh.prompt(); !strings.Contains(p, "] "+paint(RED, "2")+" ") {
		t.Errorf("no red 2: %q", p)
	}
}

func TestCleanKeys(t *testing.T) {
	cases := map[string]string{
		"añb":                     "añb",
		"a\x1b[Db":                "a\x1b[Db",
		"a\x1bOC":                 "a\x1b[C",
		"\x1b":                    "", //escape
		"a\tb":                    "ab",
		"\x1b[3~\x1b[H\x1b[F":     "",  //delete, home, end
		"\x1b[1;5C\x1bOP\x1b[[Ax": "x", //ctrl+right, F1, F1
		"\x1b[15~\x1bñy":          "y", //F5, alt+letter
		"\x01\x0c\x12z":           "z", //^A ^L ^R
		"ls\r\npwd\n":             "ls\rpwd\r",
	}
	for in, want := range cases {
		if got := cleanKeys(in); got != want {
			t.Errorf("cleanKeys(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsCompound(t *testing.T) {
	cases := map[string]bool{
		"for i in 1 2": true, "ls | while read x": true, "{ a": true, "! if a": true, "f() { a": true,
		"hello () { a": true, `rm "a()"`: false, `python -c "f()"`: false, "echo for you": false, "ls": false, `echo "| while"`: false,
	}
	for in, want := range cases {
		if got := isCompound(in); got != want {
			t.Errorf("isCompound(%q) = %v", in, got)
		}
	}
}

func TestStripComment(t *testing.T) {
	cases := map[string]string{"ls #x; rm a": "ls ", "echo a#b": "echo a#b", `echo "#a"`: `echo "#a"`}
	for in, want := range cases {
		if got := stripComment(in); got != want {
			t.Errorf("stripComment(%q) = %q", in, got)
		}
	}
}

func TestKeyReader(t *testing.T) { //^C cleans the line
	k := &keyReader{in: strings.NewReader("ab\x03\x1b[3~")}
	p := make([]byte, 3) //smaller than what we have
	var got string
	for {
		n, err := k.Read(p)
		if err != nil {
			break
		}
		got += string(p[:n])
	}
	if want := "ab\x05\x15\r"; got != want || !k.interrupted {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRemove(t *testing.T) {
	sh := testShell(t)
	wd := inTempDir(t)
	home, _ := os.UserHomeDir()

	for _, p := range []string{"/", ".", "..", "", home, wd, filepath.Dir(home)} {
		if !isProtected(p) {
			t.Errorf("%q must be protected", p)
		}
	}

	sh.execute("mkdir a b c")
	sh.execute("rm -y a nope") //one is missing: remove nothing
	if _, err := os.Stat("a"); err != nil {
		t.Error("a must survive")
	}
	sh.execute("rm -y a b")
	if left, _ := filepath.Glob("*"); !reflect.DeepEqual(left, []string{"c"}) {
		t.Errorf("left = %q", left)
	}
}

func TestVariablesAndDirs(t *testing.T) {
	sh := testShell(t)
	wd := inTempDir(t)
	t.Setenv("QSH_V", "")
	t.Setenv("OLDPWD", "")
	t.Setenv("PWD", wd)

	sh.execute("QSH_V=one && mkdir $QSH_V && cd $QSH_V")
	if now, _ := os.Getwd(); filepath.Base(now) != "one" {
		t.Errorf("now in %s", now)
	}
	sh.execute("cd -")
	if _, err := os.Stat("one"); err != nil {
		t.Error("cd - must come back")
	}
	sh.execute("cd nope || export QSH_V=two; cd nope && export QSH_V=bad")
	if got := os.Getenv("QSH_V"); got != "two" {
		t.Errorf("QSH_V = %q", got)
	}
}

func inTempDir(t *testing.T) string {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	return dir
}

func TestSplitFlags(t *testing.T) {
	flags, pos := splitFlags([]string{"-la", "--vim", "-5", "-", "file"})
	if want := []string{"-l", "-a", "--vim"}; !reflect.DeepEqual(flags, want) {
		t.Errorf("flags = %q, want %q", flags, want)
	}
	if want := []string{"-5", "-", "file"}; !reflect.DeepEqual(pos, want) {
		t.Errorf("pos = %q, want %q", pos, want)
	}
}

func TestShortenPath(t *testing.T) {
	cases := map[string]string{
		"/home/q":           "~",
		"/home/q/src":       "~/src",
		"/home/quercus":     "/home/quercus",
		"/home/q/a/b/c/d/e": "~/a/.../d/e",
	}
	for in, want := range cases {
		if got := shortenPath(in, "/home/q"); got != want {
			t.Errorf("shortenPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuiltins(t *testing.T) { //no repeated names, all runnable
	seen := map[string]string{}
	for _, c := range builtins() {
		if c.Run == nil {
			t.Errorf("%s has no Run", c.Name)
		}
		for _, n := range append([]string{c.Name}, c.Aliases...) {
			n = strings.ToLower(n)
			if other, ok := seen[n]; ok {
				t.Errorf("%q is used by %s and %s", n, other, c.Name)
			}
			seen[n] = c.Name
		}
	}
}

func TestConfig(t *testing.T) {
	sh := testShell(t)
	sh.ensureFiles()
	sh.loadConfig()
	if sh.User != "tester" || sh.pathColor != BLUE || sh.userColor != GREEN {
		t.Errorf("wrong defaults: %+v", sh)
	}

	custom := `{"user": "ana", "path_color": "RED", "user_color": "NOPE"}`
	if err := os.WriteFile(sh.configPath, []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	sh.ensureFiles() //must not overwrite
	sh.loadConfig()
	if sh.User != "ana" || sh.pathColor != RED || sh.userColor != GREEN {
		t.Errorf("custom config not applied: %+v", sh)
	}
}

func TestExecute(t *testing.T) {
	sh := testShell(t)
	dir := filepath.Join(t.TempDir(), "my dir")

	sh.execute("")
	sh.execute(`mkdir "` + dir + `"`)
	if _, err := os.Stat(dir); err != nil {
		t.Error(err)
	}

	sh.execute("QUIT")
	if !sh.done {
		t.Error("quit must end the session")
	}

	lines, err := sh.readHistory()
	if err != nil || len(lines) != 2 {
		t.Errorf("history = %q, %v", lines, err)
	}
}

func TestSplitFirst(t *testing.T) {
	cases := map[string][3]string{
		"ls":                {"ls", "", ""},
		"cd a && ls; pwd":   {"cd a ", "&&", " ls; pwd"},
		"cd a || ls":        {"cd a ", "||", " ls"},
		`echo "a && b"; ls`: {`echo "a && b"`, ";", " ls"},
		`echo a\;b`:         {`echo a\;b`, "", ""},
		"echo $(a; b)":      {"echo $(a; b)", "", ""},
		"ls 2>&1 | wc":      {"ls 2>&1 | wc", "", ""},
	}
	for in, want := range cases {
		first, op, rest := splitFirst(in)
		if got := [3]string{first, op, rest}; got != want {
			t.Errorf("splitFirst(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHasPipes(t *testing.T) {
	cases := map[string]bool{"ls | wc": true, "echo a > b": true, "sleep 1 &": true, `echo "a > b"`: false, `echo a\|b`: false}
	for in, want := range cases {
		if got := hasPipes(in); got != want {
			t.Errorf("hasPipes(%q) = %v", in, got)
		}
	}
}

func TestChain(t *testing.T) { //built-ins only: works in every system
	sh := testShell(t)
	inTempDir(t)

	sh.execute("mkdir a && cd a && mkdir b")
	sh.execute("cd nope && mkdir wrong")
	sh.execute("cd nope || mkdir c")

	for name, want := range map[string]bool{"b": true, "c": true, "wrong": false} {
		if _, err := os.Stat(name); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", name, err == nil, want)
		}
	}
}

func TestRemoveEOF(t *testing.T) { //^D must not loop, nor delete
	sh := testShell(t)
	sh.in = bufio.NewReader(strings.NewReader(""))
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}

	remove(sh, []string{file})
	if _, err := os.Stat(file); err != nil || sh.status == 0 {
		t.Errorf("file must survive: %v, status = %d", err, sh.status)
	}
}

func TestIsInside(t *testing.T) {
	cases := []struct {
		path, dir string
		want      bool
	}{
		{"/a/b", "/a", true},
		{"/a", "/a", true},
		{"/a/..x/b", "/a", true}, //..x is a normal name
		{"/a", "/a/b", false},
		{"/ab", "/a", false},
		{"", "/a", false},
	}
	for _, c := range cases {
		if got := isInside(c.path, c.dir); got != c.want {
			t.Errorf("isInside(%q, %q) = %v", c.path, c.dir, got)
		}
	}
}

func TestExitCode(t *testing.T) {
	sh := testShell(t)
	if sh.runProgram("qsh_nope_zz"); sh.status != notFound {
		t.Errorf("status = %d, want %d", sh.status, notFound)
	}
	if sh.execute("rnum x"); sh.status != 1 {
		t.Errorf("status = %d, want 1", sh.status)
	}
	if sh.execute("pwd"); sh.status != 0 {
		t.Errorf("status = %d, want 0", sh.status)
	}
}
