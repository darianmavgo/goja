package goja

import (
	"testing"
)

// Browser-shaped workloads: host objects, small scripts, strings, JSON, regexp, arrays.
// Programs are compiled once so the loop measures execution, not the parser.

func benchProgram(b *testing.B, src string) (*Runtime, *Program) {
	b.Helper()
	prg, err := Compile("browser.js", src, false)
	if err != nil {
		b.Fatal(err)
	}
	vm := New()
	b.ResetTimer()
	return vm, prg
}

func BenchmarkBrowserLoopAdd(b *testing.B) {
	vm, prg := benchProgram(b, `
		var s = 0;
		for (var i = 0; i < 2000; i++) {
			s += i;
		}
		s;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserEmptyLoop(b *testing.B) {
	vm, prg := benchProgram(b, `
		function f() {
			for (var i = 0; i < 1000; i++) {
			}
		}
		f();
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserPropGetSet(b *testing.B) {
	vm, prg := benchProgram(b, `
		var el = { nodeType: 1, nodeName: "DIV", id: "main", className: "box", childCount: 3 };
		var s = 0;
		for (var i = 0; i < 500; i++) {
			s += el.nodeType;
			s += el.childCount;
			el.className = el.id;
			el.childCount = el.childCount + 1;
		}
		s;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserClosureCall(b *testing.B) {
	vm, prg := benchProgram(b, `
		function makeHandler(node) {
			var n = 0;
			return function(extra) {
				n += extra;
				return n + node.childCount;
			};
		}
		var el = { childCount: 2 };
		var h = makeHandler(el);
		var s = 0;
		for (var i = 0; i < 400; i++) {
			s = h(1);
		}
		s;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserStringBuild(b *testing.B) {
	vm, prg := benchProgram(b, `
		var parts = ["<div id=\"", "main", "\" class=\"", "box", "\">", "hello", "</div>"];
		var html = "";
		for (var n = 0; n < 200; n++) {
			html = "";
			for (var i = 0; i < parts.length; i++) {
				html += parts[i];
			}
		}
		html;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserStringConcatLong(b *testing.B) {
	vm, prg := benchProgram(b, `
		var s = "";
		for (var i = 0; i < 4000; i++) {
			s += "x";
		}
		s.length;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserJSONParse(b *testing.B) {
	vm, prg := benchProgram(b, `
		var raw = '{"id":"main","tag":"div","cls":"box","childCount":3,"hidden":false,"attrs":{"role":"main","lang":"en"},"children":[{"tag":"span","text":"hello"},{"tag":"span","text":"world"}]}';
		var o;
		for (var i = 0; i < 50; i++) {
			o = JSON.parse(raw);
		}
		o.id;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserJSONStringify(b *testing.B) {
	vm, prg := benchProgram(b, `
		var o = {"id":"main","tag":"div","cls":"box","childCount":3,"hidden":false,"attrs":{"role":"main","lang":"en"},"children":[{"tag":"span","text":"hello"},{"tag":"span","text":"world"}]};
		var s;
		for (var i = 0; i < 50; i++) {
			s = JSON.stringify(o);
		}
		s;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserRegexp(b *testing.B) {
	vm, prg := benchProgram(b, `
		var html = '<div id="main" class="box"><span class="a">hello</span><span class="b">world</span></div>';
		var re = /<([a-z]+)([^>]*)>/g;
		var n = 0;
		for (var i = 0; i < 100; i++) {
			re.lastIndex = 0;
			var m;
			while ((m = re.exec(html)) !== null) {
				n += m[1].length;
			}
		}
		n;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserArrayOps(b *testing.B) {
	vm, prg := benchProgram(b, `
		var s = 0;
		for (var n = 0; n < 40; n++) {
			var a = [];
			for (var i = 0; i < 200; i++) {
				a.push(i);
			}
			var b = a.filter(function(x) { return x % 2 === 0; });
			var c = b.map(function(x) { return x + 1; });
			s += c.length;
		}
		s;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserObjectAlloc(b *testing.B) {
	vm, prg := benchProgram(b, `
		var s = 0;
		for (var i = 0; i < 400; i++) {
			var el = { nodeType: 1, nodeName: "DIV", id: "n", className: "box", childCount: i };
			s += el.childCount;
		}
		s;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserCharCode(b *testing.B) {
	vm, prg := benchProgram(b, `
		var s = "the quick brown fox jumps over the lazy dog. the quick brown fox jumps over the lazy dog.";
		var n = 0;
		for (var r = 0; r < 20; r++) {
			for (var i = 0; i < s.length; i++) {
				n += s.charCodeAt(i);
			}
		}
		n;
	`)
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserCompileHandlers(b *testing.B) {
	const src = `
		function onClick(ev) {
			var t = ev.target;
			if (!t) return 0;
			return t.nodeType + t.childCount;
		}
		onClick({ target: { nodeType: 1, childCount: 2 } });
	`
	for b.Loop() {
		prg, err := Compile("handler.js", src, false)
		if err != nil {
			b.Fatal(err)
		}
		vm := New()
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserCompileOnly(b *testing.B) {
	const src = `
		function onClick(ev) {
			var t = ev.target;
			if (!t) return 0;
			t.className = t.id;
			return t.nodeType + (t.childCount | 0);
		}
	`
	for b.Loop() {
		if _, err := Compile("handler.js", src, false); err != nil {
			b.Fatal(err)
		}
	}
}

type browserNode struct {
	NodeName   string
	NodeType   int
	Id         string
	ClassName  string
	ChildCount int
}

func (n *browserNode) GetAttribute(name string) string {
	switch name {
	case "id":
		return n.Id
	case "class":
		return n.ClassName
	default:
		return ""
	}
}

func (n *browserNode) SetAttribute(name, value string) {
	switch name {
	case "id":
		n.Id = value
	case "class":
		n.ClassName = value
	}
}

func (n *browserNode) AppendChild(child *browserNode) int {
	if child != nil {
		n.ChildCount++
	}
	return n.ChildCount
}

func BenchmarkBrowserHostStructGet(b *testing.B) {
	vm := New()
	node := &browserNode{NodeName: "DIV", NodeType: 1, Id: "main", ClassName: "box", ChildCount: 3}
	if err := vm.Set("node", node); err != nil {
		b.Fatal(err)
	}
	prg := MustCompile("host.js", `
		var s = 0;
		for (var i = 0; i < 500; i++) {
			s += node.NodeType;
			s += node.ChildCount;
			node.ClassName = node.Id;
		}
		s;
	`, false)
	b.ResetTimer()
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserHostStructMethod(b *testing.B) {
	vm := New()
	node := &browserNode{NodeName: "DIV", NodeType: 1, Id: "main", ClassName: "box", ChildCount: 3}
	child := &browserNode{NodeName: "SPAN", NodeType: 1, Id: "c", ChildCount: 0}
	if err := vm.Set("node", node); err != nil {
		b.Fatal(err)
	}
	if err := vm.Set("child", child); err != nil {
		b.Fatal(err)
	}
	prg := MustCompile("host.js", `
		var s = 0;
		for (var i = 0; i < 200; i++) {
			s += node.GetAttribute("id").length;
			node.SetAttribute("class", "box");
			s += node.AppendChild(child);
		}
		s;
	`, false)
	b.ResetTimer()
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

type browserDyn struct {
	props map[string]Value
}

func (d *browserDyn) Get(key string) Value {
	if d.props == nil {
		return nil
	}
	return d.props[key]
}

func (d *browserDyn) Set(key string, val Value) bool {
	if d.props == nil {
		d.props = make(map[string]Value)
	}
	d.props[key] = val
	return true
}

func (d *browserDyn) Has(key string) bool {
	_, ok := d.props[key]
	return ok
}

func (d *browserDyn) Delete(key string) bool {
	delete(d.props, key)
	return true
}

func (d *browserDyn) Keys() []string {
	keys := make([]string, 0, len(d.props))
	for k := range d.props {
		keys = append(keys, k)
	}
	return keys
}

func BenchmarkBrowserDynamicObject(b *testing.B) {
	vm := New()
	dyn := &browserDyn{props: map[string]Value{
		"nodeType":   intToValue(1),
		"nodeName":   asciiString("DIV"),
		"id":         asciiString("main"),
		"className":  asciiString("box"),
		"childCount": intToValue(3),
	}}
	vm.Set("node", vm.NewDynamicObject(dyn))
	prg := MustCompile("dyn.js", `
		var s = 0;
		for (var i = 0; i < 500; i++) {
			s += node.nodeType;
			s += node.childCount;
			node.className = node.id;
		}
		s;
	`, false)
	b.ResetTimer()
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBrowserNativeFunc(b *testing.B) {
	vm := New()
	node := &browserNode{Id: "main", ChildCount: 3}
	if err := vm.Set("getId", func(call FunctionCall) Value {
		return asciiString(node.Id)
	}); err != nil {
		b.Fatal(err)
	}
	if err := vm.Set("addChild", func(call FunctionCall) Value {
		node.ChildCount++
		return intToValue(int64(node.ChildCount))
	}); err != nil {
		b.Fatal(err)
	}
	prg := MustCompile("native.js", `
		var s = 0;
		for (var i = 0; i < 500; i++) {
			s += getId().length;
			s += addChild();
		}
		s;
	`, false)
	b.ResetTimer()
	for b.Loop() {
		if _, err := vm.RunProgram(prg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkIntToValuePositive(b *testing.B) {
	var sink Value
	for i := 0; i < b.N; i++ {
		sink = intToValue(int64(i & 255))
	}
	if sink == nil {
		b.Fatal("nil")
	}
}

func BenchmarkIntToValueNegative(b *testing.B) {
	var sink Value
	for i := 0; i < b.N; i++ {
		sink = intToValue(-int64(i&255) - 1)
	}
	if sink == nil {
		b.Fatal("nil")
	}
}
