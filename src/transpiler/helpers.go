package transpiler

import "strings"

var helperOrder = []string{
	"__alipp_truthy",
	"__alipp_div",
	"__alipp_index",
	"__alipp_len",
	"__alipp_first",
	"__alipp_last",
	"__alipp_rest",
	"__alipp_push",
	"__alipp_type",
	"__alipp_str",
	"__alipp_int",
	"__alipp_float",
	"__alipp_split",
	"__alipp_join",
	"__alipp_contains",
	"__alipp_replace",
	"__alipp_upper",
	"__alipp_lower",
	"__alipp_trim",
	"__alipp_slice",
	"__alipp_keys",
	"__alipp_values",
	"__alipp_range",
	"__alipp_abs",
	"__alipp_min",
	"__alipp_max",
	"__alipp_pow",
	"__alipp_sqrt",
	"__alipp_round",
}

var helperDeps = map[string][]string{
	"__alipp_join": {"__alipp_str"},
}

var builtinHelpers = map[string]string{
	"узундук":   "__alipp_len",
	"биринчи":   "__alipp_first",
	"акыркы":    "__alipp_last",
	"калган":    "__alipp_rest",
	"кош":       "__alipp_push",
	"түрү":      "__alipp_type",
	"сап":       "__alipp_str",
	"логика":    "__alipp_truthy",
	"сан":       "__alipp_int",
	"бөлчөк":    "__alipp_float",
	"бөл":       "__alipp_split",
	"бириктир":  "__alipp_join",
	"камтыйт":   "__alipp_contains",
	"алмаштыр":  "__alipp_replace",
	"чоң":       "__alipp_upper",
	"кичине":    "__alipp_lower",
	"тазала":    "__alipp_trim",
	"кес":       "__alipp_slice",
	"ачкычтар":  "__alipp_keys",
	"маанилер":  "__alipp_values",
	"диапазон":  "__alipp_range",
	"модуль":    "__alipp_abs",
	"минимум":   "__alipp_min",
	"максимум":  "__alipp_max",
	"даража":    "__alipp_pow",
	"тамыр":     "__alipp_sqrt",
	"тегеректе": "__alipp_round",
}

var helperDefs = map[string]string{
	"__alipp_truthy": `function __alipp_truthy(v) { return v !== false && v !== null && v !== undefined; }`,
	"__alipp_div":    `function __alipp_div(a, b) { return (Number.isInteger(a) && Number.isInteger(b)) ? Math.trunc(a / b) : (a / b); }`,
	"__alipp_index": `function __alipp_index(x, i) {
  if (typeof x === "string") {
    if (typeof i !== "number" || !Number.isInteger(i) || i < 0) return null;
    const chars = [...x];
    return i < chars.length ? chars[i] : null;
  }
  return x[i] ?? null;
}`,
	"__alipp_len": `function __alipp_len(x) {
  if (typeof x === "string") return [...x].length;
  if (Array.isArray(x)) return x.length;
  if (x !== null && typeof x === "object") return Object.keys(x).length;
  throw new TypeError("узундук: колдоого алынбаган түр");
}`,
	"__alipp_first": `function __alipp_first(arr) {
  if (!Array.isArray(arr)) throw new TypeError("биринчи: тизме талап кылынат");
  return arr.length > 0 ? arr[0] : null;
}`,
	"__alipp_last": `function __alipp_last(arr) {
  if (!Array.isArray(arr)) throw new TypeError("акыркы: тизме талап кылынат");
  return arr.length > 0 ? arr[arr.length - 1] : null;
}`,
	"__alipp_rest": `function __alipp_rest(arr) {
  if (!Array.isArray(arr)) throw new TypeError("калган: тизме талап кылынат");
  return arr.length > 0 ? arr.slice(1) : null;
}`,
	"__alipp_push": `function __alipp_push(arr, el) {
  if (!Array.isArray(arr)) throw new TypeError("кош: тизме талап кылынат");
  return [...arr, el];
}`,
	"__alipp_type": `function __alipp_type(x) {
  if (x === null || x === undefined) return "БОШ";
  if (Array.isArray(x)) return "ТИЗМЕ";
  switch (typeof x) {
    case "number": return Number.isInteger(x) ? "БҮТҮН_САН" : "БӨЛЧӨК_САН";
    case "boolean": return "ЛОГИКАЛЫК";
    case "string": return "САП";
    case "function": return "ФУНКЦИЯ";
    case "object": return "СӨЗДҮК";
    default: return "БОШ";
  }
}`,
	"__alipp_str": `function __alipp_str(x) {
  if (x === null || x === undefined) return "бош";
  if (typeof x === "boolean") return x ? "туура" : "ката";
  if (Array.isArray(x)) return "[" + x.map(__alipp_str).join(", ") + "]";
  if (typeof x === "object") {
    const pairs = Object.keys(x).map(k => k + ": " + __alipp_str(x[k])).sort();
    return "{" + pairs.join(", ") + "}";
  }
  return String(x);
}`,
	"__alipp_int": `function __alipp_int(x) {
  if (typeof x === "number") {
    if (!Number.isFinite(x)) throw new RangeError("сан: жараксыз сан");
    const r = Math.trunc(x);
    if (!Number.isSafeInteger(r)) throw new RangeError("сан: чектен ашты");
    return r === 0 ? 0 : r;
  }
  if (typeof x === "boolean") return x ? 1 : 0;
  if (typeof x === "string") {
    const s = x.trim();
    if (!/^[+-]?\d+$/.test(s)) throw new SyntaxError("сан: сапты бүтүн санга айлантуу мүмкүн эмес");
    const n = Number(s);
    if (!Number.isSafeInteger(n)) throw new RangeError("сан: чектен ашты");
    return n === 0 ? 0 : n;
  }
  throw new TypeError("сан: колдоого алынбаган түр");
}`,
	"__alipp_float": `function __alipp_float(x) {
  if (typeof x === "number") {
    if (!Number.isFinite(x)) throw new RangeError("бөлчөк: жараксыз сан");
    return x === 0 ? 0 : x;
  }
  if (typeof x === "boolean") return x ? 1 : 0;
  if (typeof x === "string") {
    const s = x.trim();
    if (!/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/.test(s)) {
      throw new SyntaxError("бөлчөк: сапты бөлчөк санга айлантуу мүмкүн эмес");
    }
    const n = Number(s);
    if (!Number.isFinite(n)) throw new RangeError("бөлчөк: жараксыз сан");
    return n === 0 ? 0 : n;
  }
  throw new TypeError("бөлчөк: колдоого алынбаган түр");
}`,
	"__alipp_split": `function __alipp_split(s, sep) {
  if (typeof s !== "string" || typeof sep !== "string") {
    throw new TypeError("бөл: эки сап талап кылынат");
  }
  return sep === "" ? [...s] : s.split(sep);
}`,
	"__alipp_join": `function __alipp_join(arr, sep) {
  if (!Array.isArray(arr)) throw new TypeError("бириктир: биринчи аргумент тизме болушу керек");
  if (typeof sep !== "string") throw new TypeError("бириктир: экинчи аргумент сап болушу керек");
  return arr.map(__alipp_str).join(sep);
}`,
	"__alipp_contains": `function __alipp_contains(x, target) {
  if (typeof x === "string") {
    if (typeof target !== "string") throw new TypeError("камтыйт: сап үчүн сап талап кылынат");
    return x.includes(target);
  }
  if (Array.isArray(x)) return x.some(el => el === target);
  if (x !== null && typeof x === "object") return Object.prototype.hasOwnProperty.call(x, String(target));
  throw new TypeError("камтыйт: сап, тизме же сөздүк талап кылынат");
}`,
	"__alipp_replace": `function __alipp_replace(s, oldStr, newStr) {
  if (typeof s !== "string" || typeof oldStr !== "string" || typeof newStr !== "string") {
    throw new TypeError("алмаштыр: үч сап талап кылынат");
  }
  if (oldStr === "") {
    const chars = [...s];
    return chars.length === 0 ? newStr : newStr + chars.join(newStr) + newStr;
  }
  return s.replaceAll(oldStr, () => newStr);
}`,
	"__alipp_upper": `function __alipp_upper(s) {
  if (typeof s !== "string") throw new TypeError("чоң: сап талап кылынат");
  return s.toUpperCase();
}`,
	"__alipp_lower": `function __alipp_lower(s) {
  if (typeof s !== "string") throw new TypeError("кичине: сап талап кылынат");
  return s.toLowerCase();
}`,
	"__alipp_trim": `function __alipp_trim(s) {
  if (typeof s !== "string") throw new TypeError("тазала: сап талап кылынат");
  return s.trim();
}`,
	"__alipp_slice": `function __alipp_slice(x, start, end) {
  if (arguments.length < 2 || arguments.length > 3) {
    throw new RangeError("кес: 2 же 3 аргумент талап кылынат");
  }
  if (typeof start !== "number" || !Number.isInteger(start)) {
    throw new TypeError("кес: баштапкы индекс бүтүн сан болушу керек");
  }
  if (arguments.length === 3 && (typeof end !== "number" || !Number.isInteger(end))) {
    throw new TypeError("кес: акыркы индекс бүтүн сан болушу керек");
  }
  if (typeof x === "string") {
    const chars = [...x];
    const len = chars.length;
    let s = start;
    let e = arguments.length === 2 ? len : end;
    if (s < 0) s = 0;
    if (s > len) s = len;
    if (e < 0) e = 0;
    if (e > len) e = len;
    if (s >= e) return "";
    return chars.slice(s, e).join("");
  }
  if (Array.isArray(x)) {
    const len = x.length;
    let s = start;
    let e = arguments.length === 2 ? len : end;
    if (s < 0) s = 0;
    if (s > len) s = len;
    if (e < 0) e = 0;
    if (e > len) e = len;
    if (s >= e) return [];
    return x.slice(s, e);
  }
  throw new TypeError("кес: сап же тизме талап кылынат");
}`,
	"__alipp_keys": `function __alipp_keys(h) {
  if (h === null || typeof h !== "object" || Array.isArray(h)) {
    throw new TypeError("ачкычтар: сөздүк талап кылынат");
  }
  return Object.keys(h).sort();
}`,
	"__alipp_values": `function __alipp_values(h) {
  if (h === null || typeof h !== "object" || Array.isArray(h)) {
    throw new TypeError("маанилер: сөздүк талап кылынат");
  }
  return Object.keys(h).sort().map(k => h[k]);
}`,
	"__alipp_range": `function __alipp_range(a, b, c) {
  if (arguments.length < 1 || arguments.length > 3) {
    throw new RangeError("диапазон: 1ден 3кө чейин аргумент талап кылынат");
  }
  let start = 0, end = a, step = 1;
  if (arguments.length === 2) {
    start = a; end = b;
  } else if (arguments.length === 3) {
    start = a; end = b; step = c;
  }
  if (typeof start !== "number" || !Number.isInteger(start) ||
      typeof end !== "number" || !Number.isInteger(end) ||
      typeof step !== "number" || !Number.isInteger(step)) {
    throw new TypeError("диапазон: бүтүн сандар талап кылынат");
  }
  if (step === 0) throw new RangeError("диапазон: кадам 0 боло албайт");
  const res = [];
  if (step > 0) {
    for (let i = start; i < end; i += step) res.push(i);
  } else {
    for (let i = start; i > end; i += step) res.push(i);
  }
  return res;
}`,
	"__alipp_abs": `function __alipp_abs(x) {
  if (typeof x !== "number") throw new TypeError("модуль: сан талап кылынат");
  const r = Math.abs(x);
  return r === 0 ? 0 : r;
}`,
	"__alipp_min": `function __alipp_min(a, b) {
  if (arguments.length < 2) throw new RangeError("минимум: кеминде 2 сан талап кылынат");
  let m = arguments[0];
  if (typeof m !== "number") throw new TypeError("минимум: сан талап кылынат");
  for (let i = 1; i < arguments.length; i++) {
    const v = arguments[i];
    if (typeof v !== "number") throw new TypeError("минимум: сан талап кылынат");
    if (v < m) m = v;
  }
  return m === 0 ? 0 : m;
}`,
	"__alipp_max": `function __alipp_max(a, b) {
  if (arguments.length < 2) throw new RangeError("максимум: кеминде 2 сан талап кылынат");
  let m = arguments[0];
  if (typeof m !== "number") throw new TypeError("максимум: сан талап кылынат");
  for (let i = 1; i < arguments.length; i++) {
    const v = arguments[i];
    if (typeof v !== "number") throw new TypeError("максимум: сан талап кылынат");
    if (v > m) m = v;
  }
  return m === 0 ? 0 : m;
}`,
	"__alipp_pow": `function __alipp_pow(base, exp) {
  if (typeof base !== "number" || typeof exp !== "number") {
    throw new TypeError("даража: эки сан талап кылынат");
  }
  const r = Math.pow(base, exp);
  return r === 0 ? 0 : r;
}`,
	"__alipp_sqrt": `function __alipp_sqrt(x) {
  if (typeof x !== "number") throw new TypeError("тамыр: сан талап кылынат");
  if (x < 0) throw new RangeError("тамыр: терс сандан квадрат тамыр алуу мүмкүн эмес");
  const r = Math.sqrt(x);
  return r === 0 ? 0 : r;
}`,
	"__alipp_round": `function __alipp_round(x) {
  if (typeof x !== "number") throw new TypeError("тегеректе: сан талап кылынат");
  const r = Math.sign(x) * Math.round(Math.abs(x));
  return r === 0 ? 0 : r;
}`,
}

func (t *transpiler) useHelper(name string) {
	if t.usedHelpers[name] {
		return
	}
	t.usedHelpers[name] = true
	for _, dep := range helperDeps[name] {
		t.useHelper(dep)
	}
}

func (t *transpiler) emitHelpers() string {
	var helpers []string
	for _, name := range helperOrder {
		if t.usedHelpers[name] {
			helpers = append(helpers, helperDefs[name])
		}
	}
	return strings.Join(helpers, "\n")
}
