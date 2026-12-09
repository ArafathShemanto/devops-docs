# Go রোডম্যাপ

Bhule jaoa Go abar hate anar recap, nijer MiniShop backend e notun feature, ar sheshe sheta ke bikri korar moto product banano. Protita lesson 15-25 minute: ek minute er sarkotha, chokhe dekhar animation, code ar asol output. Browser e dekhte `roadmap.html` kholo, lesson er alada page `documentation/index.html` e. Lesson page e animation ache, tai ogulo browser ei poro.

Ekta i niyom: tara nei. Klanto din e shudhu `documentation/level-0/cheat-sheet.html` dekho. Druto recap chaile shudhu Level 1-2 (Lesson 1-9) koro.

## Level 0: Prostuti

### Niyom

1. Din e ekta lesson, 15-25 minute. Klanto din e shudhu cheat sheet e chokh bulao, shetao gona hobe. Niyom ekta i: porpor 2 din bad na.
2. Protita patay age chobi ta chaliye dekho, tarpor code nije type koro, copy na. Hate likhle angul o mone rakhe.
3. Protita lesson er nijer folder rakho `golang/` er bhitore: `golang/01-hello`, `golang/02-basics`. Protita folder e alada `go mod init`.
4. Protita lesson e 3 ta kaj: banao, iccha kore bhango, error pore thik koro.
5. Pass er kaj ta na dekhe parle tobei tick dao.
6. Atke gele age nije 10 minute: error er prothom line ta poro (file:line bole dey kothay), `go vet ./...` chalao. Tarpor o na hole porer lesson dhoro, pore fire esho.
7. PowerShell e `curl` er jaygay `curl.exe` lekho. MiniShop chalu thakle 8080, 3000, 5432 byasto, tai ei set er server chole 8090 e.

### Age ja jana lagbe

- [ ] Terminal: PowerShell e command chalano, folder bodlano (`cd`, `ls`)
- [ ] Jekono ekta bhashay ektu programming: variable, if, loop, function ([shekho](https://go.dev/tour/))
- [ ] HTTP ar JSON: request, response, status code (Level 3 er jonno) ([shekho](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview))
- [ ] Docker er basic: image, container, `docker run` (Lesson 11, 14, 15 er jonno) ([shekho](../docker/roadmap.html))

### Setup

- [ ] Go 1.27 install, `go version` e `go1.27` dekhay ([shekho](https://go.dev/doc/install))
- [ ] VS Code e Go extension (gopls shoho), save korlei format hoy ([shekho](https://code.visualstudio.com/docs/languages/go))
- [ ] Docker Desktop chalu, `docker version` e Server dekhay ([shekho](https://docs.docker.com/get-started/get-docker/))
- [ ] Git install, `git --version` chole ([shekho](https://git-scm.com/downloads))

### Age kichu shikhecho?

Docs na dekhe 5 tai parle Lesson 5 theke shuru koro.

- [ ] Docs na dekhe ekta function likhte paro jeta `(int, error)` ferot dey
- [ ] `var x int` ar `x := 0` er parthokko bolte paro
- [ ] Notun folder e `go mod init` kore `go run .` chalate paro
- [ ] Boro hater ar choto hater naam er parthokko (exported) bolte paro
- [ ] `defer` kokhon chole bolte paro

### Porishkar rakho

Build ar test er cache kothay ar koto boro:

```
go env GOCACHE GOMODCACHE
go clean -cache
go clean -testcache
```

Code e ar lage na emon module go.mod theke sorao, lage emon ta jog koro:

```
go mod tidy
```

`go build` er banano `.exe` mocho (folder e jome jay):

```
Remove-Item *.exe
```

Lesson 11 er race detector image ar na lagle:

```
docker rmi golang:1.27
```

Shabdhan: download kora shob module muche. Porer build e abar internet theke nambe:

```
go clean -modcache
```

### Cheat sheet

Sob dorkari syntax, `go` command ar error er mane ek page e: `documentation/level-0/cheat-sheet.html`.

## Level 1: Core recap (Shoptaho 1)

### [ ] Lesson 1: Hello + go tool

Folder: `01-hello`

- **Keno:** Go te shob kaj ekta `go` command diye: chalano, build, format, test. Age ei tool ta hate ano, baki shob lesson er opor darano.
- **Topic:** module, `go mod init`, `package main`, `func main()`, `go run .`, `go build`, `gofmt`, `go vet`, `go doc`, boro hater naam (exported)
- **Lab:** `greet` er moto arekta function lekho, `bye(name string) string`, jeta `"Bye, " + name` ferot dey. `main` theke dako, `go run .` dao. Tarpor `go build` kore `.\hello.exe` nije chalao.
- **Bhango:** Obyobohrito `"os"` import ar `x := 5` rekhe `go run .` dao: build hoy na. `%d` e string diye `go vet .` chalao. `main` ke `Main` likhe dekho.
- **MiniShop:** `go.mod` e `module minishop`, ar `cmd/api/main.go` e `package main` ar `func main()`
- **Pass:** Notun folder e docs na dekhe `go mod init`, ekta `main.go`, tarpor `go run .` ar `go build` korte paro, ar duitar parthokko bolte paro
- **Docs:** [Tutorial: Get started with Go](https://go.dev/doc/tutorial/getting-started), [How to Write Go Code](https://go.dev/doc/code), [go command](https://pkg.go.dev/cmd/go)
- **Page:** [documentation/level-1/01-hello.html](documentation/level-1/01-hello.html)

File `main.go`:

```
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
	fmt.Println(greet("MiniShop"))
}

func greet(name string) string {
	return "Hello, " + name
}
```

```
mkdir 01-hello
cd 01-hello
go mod init example.com/hello
go run .
go build
.\hello.exe
go doc fmt.Println
```

### [ ] Lesson 2: Variable, type, loop

Folder: `02-basics`

- **Keno:** Variable, type ar loop shob code er it. Go ekhane koyek jaygay onno bhashar theke alada: man na dileo zero value, int ar float nije meshe na, string mane byte. Egulo mathay thakle choto bhule ar atkabe na.
- **Topic:** `var` bonam `:=`, zero value, `const` ar `iota`, string bonam byte bonam rune, type conversion, init statement shoho `if`, `for` (ar `for i := range 3`), `break` chara `switch`, fmt verb (`%v %T %d %.2f %q`)
- **Lab:** `Size` e `XL` jog koro ar `switch` e tar jonno notun `case` lekho. Tarpor `word` e nijer naam Bangla y lekho, ar `len(word)` o `utf8.RuneCountInString(word)` pashapashi chhapo (import `"unicode/utf8"`). Parthokko koto, keno?
- **Bhango:** `var dollars float64 = price / 100` likhe type error dekho. `price / 100` chhepe dekho doshomik kate. Age theke thaka `count` e abar `:=` dao.
- **MiniShop:** `getenv` e `if v := os.Getenv(key); v != ""`, ar `validateOrder` e condition chara `switch` ar `utf8.RuneCountInString`
- **Pass:** Docs na dekhe bolte paro `var s string`, `var n int`, `var err error` er man ki, `3999 / 100` koto hoy, ar `len("café")` keno 5 othocho `range` ghore 4 bar
- **Docs:** [A Tour of Go: Basics](https://go.dev/tour/basics/1), [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings), [fmt package](https://pkg.go.dev/fmt)
- **Page:** [documentation/level-1/02-basics.html](documentation/level-1/02-basics.html)

File `main.go`:

```
package main

import (
	"fmt"
	"strconv"
)

type Size int

const (
	Small Size = iota
	Medium
	Large
)

func main() {
	var count int
	var name string
	var inStock bool
	fmt.Printf("%d %q %t\n", count, name, inStock)

	price := 3999
	dollars := float64(price) / 100
	fmt.Printf("%d cents = $%.2f (%T)\n", price, dollars, dollars)

	n, err := strconv.Atoi("42")
	fmt.Println(n+1, err)

	word := "café"
	fmt.Println(len(word), "bytes")
	for i, r := range word {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	if stock := 0; stock == 0 {
		fmt.Println("out of stock")
	}

	size := Medium
	switch size {
	case Small:
		fmt.Println("small box")
	case Medium, Large:
		fmt.Println("big box, size", size)
	}
}
```

```
go run .
```

### [ ] Lesson 3: Function, closure, defer

Folder: `03-func`

- **Keno:** Go te error ashe function er ferot man hoye, ar porishkarer kaj hoy `defer` diye. Ei duto na bujhle MiniShop er pray kono function pora jay na.
- **Topic:** Ekadhik return `(int, error)`, variadic `...int` ar `s...`, function value, closure (counter), `defer`: function sheshe, ulto krome (LIFO), argument hishab hoy `defer` line ei
- **Lab:** `counter` er moto `adder(step int) func() int` lekho: `a := adder(10)` korle `a()` prothombar 10, tarpor 20 debe. Tarpor `work()` e `x = 2` er pore chaturtho ekta `defer fmt.Println("defer 4, x =", x)` jog koro. Chalanor age likhe rakho kon krome ar kon x chhapa hobe, tarpor melao.
- **Bhango:** `q := divide(10, 3)` diye `assignment mismatch` dekho, `if` er baire `return` chara `missing return`, ar `...` chara `sum(prices)`.
- **MiniShop:** `config.Load()` er `required` closure ekoi `errs` e `append` kore, sheshe `errors.Join(errs...)`; `run` e `defer stop()` ar `defer pool.Close()`
- **Pass:** Docs na dekhe ekta `counter()` closure likhte paro, ar bolte paro tinta `defer` kon krome chole ar `defer fmt.Println(x)` kon `x` chhape
- **Docs:** [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover), [Go by Example: Closures](https://gobyexample.com/closures), [Go by Example: Variadic Functions](https://gobyexample.com/variadic-functions)
- **Page:** [documentation/level-1/03-func.html](documentation/level-1/03-func.html)

File `main.go`:

```
package main

import (
	"errors"
	"fmt"
	"strings"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func work() {
	x := 1
	defer fmt.Println("defer 1, x =", x)
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3")
	x = 2
	fmt.Println("working, x =", x)
}

func main() {
	q, err := divide(10, 3)
	fmt.Println(q, err)
	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(sum(1, 2, 3))
	prices := []int{4, 5}
	fmt.Println(sum(prices...))

	next := counter()
	fmt.Println(next(), next(), next())

	shout := strings.ToUpper
	fmt.Println(shout("go"))

	work()
	fmt.Println("main ends")
}
```

```
go run .
```

### [ ] Lesson 4: Package + Project 1

Folder: `04-project-1`

- **Keno:** Ei porjonto shob chhilo ek file e. Ashol project e code bhag hoy package e, ar kon naam baire jabe seta thik kore namer prothom okkhor. Ekhane prothom choto project: duita package e ekta `wordcount` CLI.
- **Topic:** package mane folder, exported (boro hat) bonam unexported, `internal/`, `cmd/` riti, `go get`, `go.sum`, `go mod tidy`, `flag` package, `go build -o`, Project 1: `wordcount` CLI
- **Lab:** `-l` flag jog koro, jeta shudhu line shongkha chhape, tarpor `go build -o wc.exe .` abar diye `.\wc.exe -h` e notun flag dekho. Sheshe `note.txt` e ekta Bangla line jog kore chalao: `chars` gona hoy `utf8.RuneCountInString` diye, tai ashe rune er shongkha, byte er na.
- **Bhango:** `main` theke `count.countWords` dako: `undefined`. File chara ar na-thaka file diye chaliye `exit status 2` ar `1` dekho.
- **MiniShop:** `cmd/api` e `package main`, baki shob `internal/config`, `internal/handler`, `internal/repository`, `internal/db` e, import hoy `minishop/internal/...` diye
- **Pass:** Docs na dekhe `internal/` shoho duita package er ekta choto CLI banate paro, ar bolte paro keno `count.countWords` daka jay na ar `go.sum` ki rakhe
- **Docs:** [Organizing a Go module](https://go.dev/doc/modules/layout), [Managing dependencies](https://go.dev/doc/modules/managing-dependencies), [flag package](https://pkg.go.dev/flag)
- **Page:** [documentation/level-1/04-project-1.html](documentation/level-1/04-project-1.html)

File `internal/count/count.go`:

```
// Package count counts lines, words and characters.
package count

import (
	"bufio"
	"io"
	"strings"
	"unicode/utf8"
)

// Stats is what Count found.
type Stats struct {
	Lines, Words, Chars int
}

// Count reads r to the end.
func Count(r io.Reader) (Stats, error) {
	var s Stats
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		s.Lines++
		s.Words += countWords(line)
		s.Chars += utf8.RuneCountInString(line)
	}
	return s, sc.Err()
}

func countWords(line string) int {
	return len(strings.Fields(line))
}
```

File `main.go`:

```
package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/wordcount/internal/count"
)

func main() {
	wordsOnly := flag.Bool("w", false, "print only the word count")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: wordcount [-w] FILE")
		os.Exit(2)
	}

	f, err := os.Open(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	s, err := count.Count(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *wordsOnly {
		fmt.Println(s.Words)
		return
	}
	fmt.Printf("%d lines, %d words, %d chars\n", s.Lines, s.Words, s.Chars)
}
```

File `note.txt`:

```
Go is simple.
Go is fast
and fun.
```

```
mkdir 04-project-1
cd 04-project-1
go mod init example.com/wordcount
go run . note.txt
go run . -w note.txt
go build -o wc.exe .
.\wc.exe note.txt
.\wc.exe -h
go get golang.org/x/text@latest
go mod tidy
```

## Level 2: Go er nijoshsho jinish (Shoptaho 2)

### [ ] Lesson 5: Slice

Folder: `05-slice`

- **Keno:** Go te list manei slice, ar slice er bhul gulo chupchap ghote: error ashe na, shudhu onno jaygar data bodle jay. Bhitorer tinta man bujhle ei bhul ar hoy na.
- **Topic:** array bonam slice, slice header (ptr, len, cap), ekoi array bhagabhagi, `append` ar notun array, `copy`, `slices.Clone`, nil bonam empty (JSON `null` bonam `[]`), `slices` package
- **Lab:** Ekta function lekho `last3(s []int) []int` jeta shesh tinta ferot dey. Ferot paoa slice e `[0] = 0` kore dekho mul slice bodlay kina. Bodlale `slices.Clone` diye thik koro.
- **Bhango:** `s[5]` diye `index out of range` panic dekho. `first := orig[:2]` kore `append` dao: `orig` chupchap bodle jay, `orig[:2:2]` diye thik koro.
- **MiniShop:** `PlaceOrder` e `make([]int64, 0, n)` + `append` + `slices.Sort`, ar `sqlc.yaml` e `emit_empty_slices` jate JSON e `[]` ashe
- **Pass:** Chobi ta na dekhe khatay eke bolte paro `s := arr[1:3]` er por `append` kokhon arr bodlay ar kokhon notun array ney, ar JSON e `null` ar `[]` kotha theke ashe
- **Docs:** [Go Slices: usage and internals](https://go.dev/blog/slices-intro), [slices package](https://pkg.go.dev/slices), [A Tour of Go: Slices](https://go.dev/tour/moretypes/7)
- **Page:** [documentation/level-2/05-slice.html](documentation/level-2/05-slice.html)

File `main.go`:

```
package main

import (
	"encoding/json"
	"fmt"
	"slices"
)

func main() {
	arr := [5]int{10, 20, 30, 40, 50}
	s := arr[1:3]
	fmt.Println(s, len(s), cap(s))

	s[0] = 99
	fmt.Println(arr)

	s = append(s, 7)
	fmt.Println(arr)

	var nums []int
	for i := range 5 {
		nums = append(nums, i)
		fmt.Printf("len=%d cap=%d\n", len(nums), cap(nums))
	}

	a := []int{1, 2, 3}
	b := a
	c := slices.Clone(a)
	b[0] = 100
	fmt.Println(a, c)

	var none []string
	empty := []string{}
	j1, _ := json.Marshal(none)
	j2, _ := json.Marshal(empty)
	fmt.Println(none == nil, string(j1), string(j2))

	names := []string{"pen", "cup", "bag"}
	slices.Sort(names)
	fmt.Println(names, slices.Contains(names, "cup"), slices.Index(names, "pen"))
}
```

```
go run .
```

### [ ] Lesson 6: Map, struct, JSON

Folder: `06-map-struct`

- **Keno:** API te ja ashe ar jay shob JSON, ar Go te JSON mane struct ar map. Ekhaner bhul gulo chupchap: tag e ekta space ba choto hater ekta field, error ashe na, shudhu data haray.
- **Topic:** map literal ar `make`, comma-ok `v, ok := m[k]`, `delete`, nil map e lekha panic, elomelo krom ar `slices.Sorted(maps.Keys(m))`, struct, struct tag `json:"name,omitempty"`, `encoding/json` Marshal/Unmarshal, unexported field bad, anonymous struct
- **Lab:** `map[string][]string` banao: category theke jinish er naam er list. Category gulo shajano krome print koro. Tarpor `Order` struct lekho (`CustomerName`, `Items`, khali hole bad jaoa `Note`), `json.Marshal` kore key gulo dekho.
- **Bhango:** nil map e likhe `assignment to entry in nil map` panic dekho. Choto hater field diye `json.Marshal` koro: `{}`. Tag e comma r pore space diye `go vet .` chalao.
- **MiniShop:** `store.go` te `NewOrder` er json tag, `setStock` e anonymous struct, `validateOrder` e `make(map[int64]int32)` ar `+=`
- **Pass:** Na dekhe emon struct likhte paro jar JSON hoy `{"id":1,"name":"Pen"}` ar khali `image_url` bad jay, ar bolte paro nil map e kon kaj chole ar konta panic kore
- **Docs:** [Go maps in action](https://go.dev/blog/maps), [JSON and Go](https://go.dev/blog/json), [encoding/json package](https://pkg.go.dev/encoding/json)
- **Page:** [documentation/level-2/06-map-struct.html](documentation/level-2/06-map-struct.html)

File `main.go`:

```
package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Product struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
	ImageURL   string `json:"image_url,omitempty"`
	note       string
}

func main() {
	stock := map[string]int{"pen": 10, "cup": 0}
	stock["bag"] = 5
	n, ok := stock["lamp"]
	fmt.Println(n, ok)
	if n, ok := stock["cup"]; ok {
		fmt.Println("cup is known, stock", n)
	}
	delete(stock, "pen")
	for _, k := range slices.Sorted(maps.Keys(stock)) {
		fmt.Println(k, stock[k])
	}

	p := Product{ID: 1, Name: "Pen", PriceCents: 199, note: "hidden"}
	fmt.Printf("%+v\n", p)
	b, _ := json.Marshal(p)
	fmt.Println(string(b))

	var back Product
	err := json.Unmarshal([]byte(`{"id":2,"name":"Cup","price_cents":499}`), &back)
	fmt.Printf("%+v %v\n", back, err)

	point := struct{ X, Y int }{1, 2}
	fmt.Println(point.X + point.Y)
}
```

```
go run .
```

### [ ] Lesson 7: Pointer, method

Folder: `07-pointer-method`

- **Keno:** Go te function e kichu dile tar copy jay. Kokhon ashol jinish ta bodlay ar kokhon shudhu copy, eta na bujhle code chole kintu kaj hoy na, error o ashe na. MiniShop er store ar handler duitai pointer diye chole.
- **Topic:** struct dile copy, `&` ar `*`, value bonam pointer receiver, constructor `NewX() *X`, nil pointer panic, optional field e pointer (`*int32` nil mane pathano hoyni), Go 1.26 er `new(expr)`
- **Lab:** `type Counter struct{ n int }` lekho, `Inc()` ar `Value() int` method dao. Age value receiver diye tinbar `Inc` dako, tarpor pointer receiver kore abar. Sheshe `NewCounter(start int) *Counter` lekho.
- **Bhango:** `var s *Store` kore `s.Sell()`: nil pointer panic. `Sell` ke value receiver koro: bikri chupchap haray. Na pathano `stock` e `*req.Stock` pore abar panic dekho.
- **MiniShop:** `NewPostgresStore` ferot dey `*PostgresStore`, shob method e `*PostgresStore` receiver, `setStock` e `Stock *int32` ar `if in.Stock == nil`
- **Pass:** Na dekhe bolte paro `addValue(c)` ar `addPointer(&c)` er por `c.Items` koto hoy ar keno, ar `*int32` diye JSON er "pathayni" ar "0 pathiyeche" alada kore dekhate paro
- **Docs:** [A Tour of Go: Pointer receivers](https://go.dev/tour/methods/4), [Go FAQ: methods on values or pointers](https://go.dev/doc/faq#methods_on_values_or_pointers), [Go 1.26 release notes](https://go.dev/doc/go1.26)
- **Page:** [documentation/level-2/07-pointer-method.html](documentation/level-2/07-pointer-method.html)

File `main.go`:

```
package main

import (
	"encoding/json"
	"fmt"
)

type Cart struct {
	Items int
}

func addValue(c Cart)    { c.Items++ }
func addPointer(c *Cart) { c.Items++ }

func (c Cart) Count() int { return c.Items }
func (c *Cart) Add(n int) { c.Items += n }

type Store struct {
	name  string
	sales int
}

func NewStore(name string) *Store {
	return &Store{name: name}
}

func (s *Store) Sell() { s.sales++ }

func main() {
	c := Cart{}
	addValue(c)
	fmt.Println("after addValue:", c.Items)
	addPointer(&c)
	fmt.Println("after addPointer:", c.Items)
	c.Add(2)
	fmt.Println("Count:", c.Count())

	p := &c
	p.Items = 10
	fmt.Println(c.Items, *p == c)

	s := NewStore("minishop")
	s.Sell()
	s.Sell()
	fmt.Println(s.name, s.sales)

	var req struct {
		Stock *int32 `json:"stock"`
	}
	json.Unmarshal([]byte(`{}`), &req)
	fmt.Println("stock sent?", req.Stock != nil)
	json.Unmarshal([]byte(`{"stock":0}`), &req)
	fmt.Println("stock sent?", req.Stock != nil, "value", *req.Stock)

	limit := new(int32(5))
	fmt.Println(*limit)
}
```

```
go run .
```

### [ ] Lesson 8: Interface

Folder: `08-interface`

- **Keno:** MiniShop er handler jane na data Postgres theke ashe naki test er banano store theke: she shudhu ekta interface chene. Ei ek koushole database chara test chole, ar store bodlaleo handler bodlate hoy na.
- **Topic:** interface, `implements` chara mela, choto interface, dependency hishebe interface, test er fake, embedding, type switch, nil interface er fand, generics er jhalok (`Map[T, U any]`, `slices.Contains` er signature)
- **Lab:** `Notifier` interface banao (`Notify(msg string) error`). Duita type lekho: `consoleNotifier` ar `fakeNotifier` (message slice e jomay). `checkout(n Notifier)` duita diyei dako, sheshe `fakeNotifier` er slice dekhe bolo thik message gechhe kina.
- **Bhango:** `List` ke `Lst` likhe `missing method List` dekho. Receiver pointer kore value dao: `method List has pointer receiver`. nil `*NotFoundError` ferot diye `err == nil` false dekho.
- **Note:** Go 1.27 theke embed kora struct er field shoshori literal e lekha jay (`Shop{prefix: ...}`). `go.mod` e `go 1.26` thakle compiler bole `requires go1.27 or later`. Ei koushol er naam **repository pattern**; Lesson 16 theke protita module e eta-i `repository.go`.
- **MiniShop:** `store.go` te `Store` interface, `handler_test.go` te `fakeStore`, `middleware.go` te `statusRecorder` embed kore `http.ResponseWriter`
- **Pass:** Na dekhe ek method er ekta interface, tar duita type (ekta fake) ar sheta neoa ekta function likhte paro, ar bolte paro nil pointer bhora interface keno nil na
- **Docs:** [Effective Go: Interfaces](https://go.dev/doc/effective_go#interfaces), [Go FAQ: Why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error), [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics)
- **Page:** [documentation/level-2/08-interface.html](documentation/level-2/08-interface.html)

File `main.go`:

```
package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

type Product struct {
	Name  string
	Stock int
}

// String makes Product a fmt.Stringer.
func (p Product) String() string {
	return fmt.Sprintf("%s (%d left)", p.Name, p.Stock)
}

// Store is all that report needs.
type Store interface {
	List() ([]Product, error)
}

type memoryStore struct{ items []Product }

func (m memoryStore) List() ([]Product, error) { return m.items, nil }

type brokenStore struct{}

func (brokenStore) List() ([]Product, error) {
	return nil, errors.New("database down")
}

func report(s Store) {
	items, err := s.List()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for _, p := range items {
		fmt.Println(p)
	}
}

func describe(v any) string {
	switch x := v.(type) {
	case int:
		return "int " + strconv.Itoa(x)
	case string:
		return "string " + x
	case fmt.Stringer:
		return "Stringer " + x.String()
	default:
		return fmt.Sprintf("other %T", x)
	}
}

type Logger struct{ prefix string }

func (l Logger) Log(msg string) { fmt.Println(l.prefix + msg) }

type Shop struct {
	Logger
	Name string
}

func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}

func main() {
	report(memoryStore{items: []Product{{"pen", 10}, {"cup", 0}}})
	report(brokenStore{})

	fmt.Println(describe(42))
	fmt.Println(describe("hi"))
	fmt.Println(describe(Product{"lamp", 1}))
	fmt.Println(describe(3.5))

	shop := Shop{Logger: Logger{prefix: "[shop] "}, Name: "mini"}
	shop.Log("open")

	var missing *brokenStore
	var s Store = missing
	fmt.Println(missing == nil, s == nil)

	fmt.Println(slices.Contains([]string{"pen", "cup"}, "cup"))
	fmt.Println(Map([]int{1, 2, 3}, func(n int) string { return strconv.Itoa(n * n) }))
}
```

```
go run .
```

### [ ] Lesson 9: Error

Folder: `09-error`

- **Keno:** Go te exception nei: error ekta shadharon man, function sheta ferot dey ar tumi dekho. MiniShop er store bhul korle 400, 404, 409 na 500, sheta thik hoy error chine niye, tai error morano ar chena duitai jante hobe.
- **Topic:** error ekta man, `errors.New`, sentinel error, `fmt.Errorf("...: %w", err)` diye morano, `errors.Is`, Go 1.26 er `errors.AsType[*T](err)` (age `errors.As`), `errors.Join`, panic shudhu bug er jonno, bhul hole agei fero
- **Lab:** `withdraw(balance, amount int) (int, error)` lekho: `amount <= 0` hole `&AmountError{...}`, balance kom hole `%w` diye `ErrInsufficientFunds`. `main` e tinta ghotona chalao, `errors.Is` ar `errors.AsType` diye alada message print koro.
- **Bhango:** `errors.Is` er jaygay `err == ErrNotFound` diye 404 ke 500 hote dekho. `%w` er jaygay `%v` diye abar 500. `AsType[ValidationError]` e `*` bad diye compile error poro.
- **MiniShop:** `store.go` er sentinel `var (...)`, `SetStock` e `%w` diye morano, `writeStoreError` e `errors.Is` theke 400/404/409/500, `config.Load()` e `errors.Join`
- **Pass:** Na dekhe ekta sentinel error baniye `%w` diye moraite paro, `errors.Is` diye chine HTTP status bachte paro, ar bolte paro `%v` dile ki haray
- **Docs:** [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors), [Error handling and Go](https://go.dev/blog/error-handling-and-go), [errors package](https://pkg.go.dev/errors)
- **Page:** [documentation/level-2/09-error.html](documentation/level-2/09-error.html)

File `main.go`:

```
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

var (
	ErrNotFound = errors.New("product not found")
	ErrNoStock  = errors.New("insufficient stock")
)

// ValidationError says which field was wrong.
type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string { return e.Field + " is invalid" }

func buy(id, qty int) error {
	if qty <= 0 {
		return &ValidationError{Field: "quantity"}
	}
	if id != 1 {
		return fmt.Errorf("buy %d: %w", id, ErrNotFound)
	}
	if qty > 3 {
		return fmt.Errorf("buy %d x%d: %w", id, qty, ErrNoStock)
	}
	return nil
}

func status(err error) int {
	if err == nil {
		return 201
	}
	if _, ok := errors.AsType[*ValidationError](err); ok {
		return 400
	}
	switch {
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrNoStock):
		return 409
	default:
		return 500
	}
}

func main() {
	tries := []struct{ id, qty int }{{1, 2}, {7, 1}, {1, 9}, {1, 0}}
	for _, t := range tries {
		err := buy(t.id, t.qty)
		fmt.Println(status(err), err)
	}

	_, err := os.Open("nai.txt")
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("op:", pe.Op, "path:", pe.Path)
	}

	err = errors.Join(
		errors.New("DB_HOST is required"),
		errors.New("PORT must be a number"),
	)
	fmt.Println(err)
}
```

```
go run .
```

## Level 3: Test, concurrency, web (Shoptaho 3)

### [ ] Lesson 10: Test

Folder: `10-test`

- **Keno:** Test holo code er nijer paharadar: ekbar lekho, tarpor protita bodoler por ek command e jano kichu bhanglo kina. MiniShop er test porte ar notun feature er test likhte ei chhach tai lagbe.
- **Topic:** `_test.go` file, `func TestX(t *testing.T)`, `t.Errorf` bonam `t.Fatalf`, table-driven test ar `t.Run`, `go test ./...`, `-v`, `-run`, `-cover`, `t.Context()`
- **Lab:** `price.go` e `Discount(cents int64, percent int) int64` lekho (1000 e 10% mane 900). Ontoto char row er table-driven test lekho: 0%, 100%, ekta shadharon, ar ekta jekhane bhage doshomik ashe (jemon 999 e 10%), shekhane ki asha korbe age thik koro. Tarpor `go test -cover ./...`.
- **Bhango:** `%02d` ke `%d` kore `go test ./...` dao: duita row FAIL, message poro. `-run TestFormatcents` diye dekho `[no tests to run]` keno PASS na.
- **MiniShop:** `handler_test.go` er `TestPlaceOrderStatus` table (fake store diye status melano), ar `postgres_test.go` er `TestValidateOrder`
- **Pass:** Docs na dekhe `ParseQuantity` er jonno table-driven test likhte paro (bhalo ar kharap input miliye), ar `-run` diye shudhu ekta row chalate paro
- **Docs:** [testing package](https://pkg.go.dev/testing), [Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests), [Go by Example: Testing and Benchmarking](https://gobyexample.com/testing-and-benchmarking)
- **Page:** [documentation/level-3/10-test.html](documentation/level-3/10-test.html)

File `price.go`:

```
// Package price formats money and reads quantities.
package price

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrBadQuantity = errors.New("bad quantity")

// FormatCents turns 3999 into "$39.99".
func FormatCents(c int64) string {
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	return fmt.Sprintf("%s$%d.%02d", sign, c/100, c%100)
}

// ParseQuantity accepts 1 to 99.
func ParseQuantity(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 99 {
		return 0, fmt.Errorf("%w: %q", ErrBadQuantity, s)
	}
	return n, nil
}
```

File `price_test.go`:

```
package price

import (
	"errors"
	"testing"
)

func TestFormatCents(t *testing.T) {
	tests := []struct {
		name string
		in   int64
		want string
	}{
		{"normal", 3999, "$39.99"},
		{"cents only", 5, "$0.05"},
		{"zero", 0, "$0.00"},
		{"negative", -150, "-$1.50"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatCents(tt.in); got != tt.want {
				t.Errorf("FormatCents(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseQuantity(t *testing.T) {
	if n, err := ParseQuantity("3"); n != 3 || err != nil {
		t.Fatalf("ParseQuantity(\"3\") = %d, %v; want 3, nil", n, err)
	}
	for _, bad := range []string{"0", "100", "abc", ""} {
		if _, err := ParseQuantity(bad); !errors.Is(err, ErrBadQuantity) {
			t.Errorf("ParseQuantity(%q) error = %v, want ErrBadQuantity", bad, err)
		}
	}
}
```

```
go test ./...
go test -v ./...
go test -run 'TestFormatCents/negative' -v ./...
go test -cover ./...
```

### [ ] Lesson 11: Goroutine, channel

Folder: `11-goroutine`

- **Keno:** MiniShop er server protita request alada goroutine e chalay, ar shutdown o chole channel ar `select` diye. Koyekta niyom janle deadlock ar data race dekhe chinte parbe, bhoy lagbe na.
- **Topic:** `go f()`, main shesh mane shob shesh, `sync.WaitGroup` ar `wg.Go` (Go 1.25), unbuffered ar buffered channel, `close` + `range`, `select` ar `time.After`, `sync.Mutex`, deadlock, data race ar `-race`
- **Lab:** Ekta `Counter` struct banao: bhitore `mu sync.Mutex` ar `n int`, ar pointer receiver e `Inc()` method (Lesson 7). 1000 ta goroutine e `Inc()` dako, `Wait()` er por `n` chhapao: shob shomoy 1000. Tarpor receiver ke value (`func (c Counter) Inc()`) kore dekho fol ki ashe, ar `go vet .` ki bole.
- **Bhango:** Shudhu `main` theke unbuffered channel e pathao: `all goroutines are asleep - deadlock!`. `go fmt.Println(...)` er porei `main` shesh koro: goroutine er line ashe na.
- **MiniShop:** `main.go` e `serveErr` channel + `go func()` + `select`, ar `handler.go` e `ready atomic.Bool`
- **Pass:** Na dekhe bolte paro unbuffered ar buffered channel e pathano kokhon atkay, ar `wg.Go` diye 10 ta goroutine chaliye shobgulor jonno opekkha korte paro
- **Docs:** [A Tour of Go: Goroutines](https://go.dev/tour/concurrency/1), [Data Race Detector](https://go.dev/doc/articles/race_detector), [Go by Example: Select](https://gobyexample.com/select)
- **Page:** [documentation/level-3/11-goroutine.html](documentation/level-3/11-goroutine.html)

File `main.go`:

```
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			time.Sleep(time.Duration(3-i) * 20 * time.Millisecond)
			fmt.Println("worker", i, "done")
		})
	}
	wg.Wait()

	orders := make(chan string)
	go func() { orders <- "order #1" }()
	fmt.Println("got", <-orders)

	jobs := make(chan int, 3)
	for j := range 3 {
		jobs <- j + 1
	}
	close(jobs)
	for j := range jobs {
		fmt.Println("job", j)
	}

	slow := make(chan string, 1)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slow <- "late answer"
	}()
	select {
	case msg := <-slow:
		fmt.Println(msg)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("timeout")
	}

	var mu sync.Mutex
	hits := 0
	var all sync.WaitGroup
	for range 1000 {
		all.Go(func() {
			mu.Lock()
			hits++
			mu.Unlock()
		})
	}
	all.Wait()
	fmt.Println("hits", hits)
}
```

File `race/main.go`:

```
package main

import (
	"fmt"
	"sync"
)

func main() {
	hits := 0
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			hits++
		})
	}
	wg.Wait()
	fmt.Println("hits", hits)
}
```

```
go run .
go run ./race
go run ./race
go run ./race
go run -race ./race
docker run --rm -v "${PWD}:/src" -w /src golang:1.27 go run -race ./race
```

### [ ] Lesson 12: Context, graceful shutdown

Folder: `12-context`

- **Keno:** Ekta kaj batil hole (user chole gelo, shomoy phuralo, server bondho hocche) tar nicher shob kajke thamar khobor dite hoy. Go te shei khobor boye ney `context`, ar MiniShop er graceful shutdown puro ta er opor darano.
- **Topic:** `context.Context` prothom parameter, `WithTimeout`, `WithCancel`, `defer cancel()`, `ctx.Done()`, `ctx.Err()`, cancel gach dhore niche name, `r.Context()`, `signal.NotifyContext`, `http.Server.Shutdown`
- **Lab:** Server chalu rekhe `curl.exe localhost:8090/slow` dao, ar 1 second por curl er terminal e Ctrl+C chapo. Server er log e `client gave up` line ta ashe kina ar `err` e ki lekha, dekho. Tarpor `slow` e `context.WithTimeout(r.Context(), time.Second)` diye handler ke nijei 1 second e thamao.
- **Bhango:** `ctx, _ := context.WithTimeout(...)` likhe `go vet .` dao: context leak. `slowQuery` ke shudhu `time.Sleep` korao: timeout ar Ctrl+C kichui thamay na.
- **MiniShop:** `main.go` e `signal.NotifyContext`, `h.MarkNotReady()`, `time.Sleep(cfg.ShutdownDelay)`, `srv.Shutdown(shutdownCtx)`; `Connect` e child ctx ar `select`
- **Pass:** Na dekhe ekta server likhte paro jeta Ctrl+C pele `Shutdown` diye cholman request shesh kore thame, ar bolte paro `context canceled` ar `context deadline exceeded` kokhon ashe
- **Docs:** [context package](https://pkg.go.dev/context), [Go Concurrency Patterns: Context](https://go.dev/blog/context), [http.Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown)
- **Page:** [documentation/level-3/12-context.html](documentation/level-3/12-context.html)

File `main.go`:

```
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"
)

func slowQuery(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	fmt.Println("fast:", slowQuery(ctx, 10*time.Millisecond))
	err := slowQuery(ctx, time.Second)
	fmt.Println("slow:", err, errors.Is(err, context.DeadlineExceeded))

	parent, stopAll := context.WithCancel(context.Background())
	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()
	stopAll()
	<-child.Done()
	fmt.Println("child:", child.Err())

	sig, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	fmt.Println("working for 5s, press Ctrl+C to stop early")
	if err := slowQuery(sig, 5*time.Second); err != nil {
		fmt.Println("stopped:", err)
		return
	}
	fmt.Println("finished")
}
```

File `server/main.go`:

```
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func slow(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(3 * time.Second):
		fmt.Fprintln(w, "slow answer done")
	case <-r.Context().Done():
		slog.Info("client gave up", "err", r.Context().Err())
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", slow)
	srv := &http.Server{Addr: ":8090", Handler: mux}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server", "err", err)
			os.Exit(1)
		}
	}()
	slog.Info("listening", "addr", srv.Addr)

	<-ctx.Done()
	slog.Info("shutting down, waiting for open requests")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
		return
	}
	slog.Info("stopped")
}
```

```
go run .
go run .
go run ./server
curl.exe localhost:8090/slow
```

### [ ] Lesson 13: Project 2: Todo API

Folder: `13-project-2`

- **Keno:** E porjonto ja shikhle (struct, JSON, error, mutex, test) shob eksathe ekta chhoto HTTP API te. MiniShop er handler ei chhacher i boro rup, tai eta nije banale porer lesson e MiniShop pora shohoj hobe.
- **Topic:** `net/http` server, ServeMux e method ar path pattern (`GET /todos/{id}`, `r.PathValue`, Go 1.22), JSON body decode, status code shoho JSON uttor, 400/404/201/204, logging middleware, mutex diye map store, `httptest`, `log/slog`
- **Lab:** Todo ke done korar route jog koro: `PATCH /todos/{id}`, body `{"done":true}`. Store e `SetDone(id int, done bool) (Todo, error)` lekho (mutex bhulo na), handler e 400, 404 ar 200, ar test table e tinta row: thik ache, bhul id, nei emon id.
- **Bhango:** `r.PathValue("ID")` likhe `go test ./...` dao: `get one` ar `missing` FAIL. Error er por `return` muche `/todos/abc` chao: body te duita JSON ar `superfluous response.WriteHeader`.
- **MiniShop:** `handler.go` er `New(...)` e route table ar `logRequests(serverHeaders(...))`, `respond.go` e `writeJSON`
- **Pass:** Charta file na dekhe abar likhte paro (store, handler, main, test), ar notun ekta route jog kore tar test row likhte paro
- **Docs:** [Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements), [net/http/httptest package](https://pkg.go.dev/net/http/httptest), [Structured Logging with slog](https://go.dev/blog/slog)
- **Page:** [documentation/level-3/13-project-2.html](documentation/level-3/13-project-2.html)

File `store.go`:

```
package main

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var (
	ErrNotFound = errors.New("todo not found")
	ErrNoTitle  = errors.New("title is required")
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Store keeps todos in memory. The mutex lets many requests use it at once.
type Store struct {
	mu    sync.Mutex
	next  int
	items map[int]Todo
}

func NewStore() *Store {
	return &Store{next: 1, items: map[int]Todo{}}
}

func (s *Store) Add(title string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, ErrNoTitle
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Todo{ID: s.next, Title: title}
	s.items[t.ID] = t
	s.next++
	return t, nil
}

func (s *Store) Get(id int) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (s *Store) List() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Todo, 0, len(s.items))
	for _, t := range s.items {
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b Todo) int { return a.ID - b.ID })
	return out
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}
```

File `handler.go`:

```
package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

func newHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, store.List())
	})
	mux.HandleFunc("POST /todos", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		t, err := store.Add(in.Title)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, t)
	})
	mux.HandleFunc("GET /todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id must be a number")
			return
		}
		t, err := store.Get(id)
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, t)
	})
	mux.HandleFunc("DELETE /todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id must be a number")
			return
		}
		if err := store.Delete(id); err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return logRequests(mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// logRequests wraps any handler and logs one line per request.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "took", time.Since(start).Round(time.Microsecond))
	})
}
```

File `main.go`:

```
package main

import (
	"log/slog"
	"net/http"
	"os"
)

func main() {
	store := NewStore()
	slog.Info("listening", "addr", ":8090")
	if err := http.ListenAndServe(":8090", newHandler(store)); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
```

File `handler_test.go`:

```
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTodoAPI(t *testing.T) {
	h := newHandler(NewStore())
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"create", "POST", "/todos", `{"title":"learn go"}`, http.StatusCreated},
		{"empty title", "POST", "/todos", `{"title":"  "}`, http.StatusBadRequest},
		{"broken json", "POST", "/todos", `{"title":`, http.StatusBadRequest},
		{"get one", "GET", "/todos/1", "", http.StatusOK},
		{"missing", "GET", "/todos/99", "", http.StatusNotFound},
		{"bad id", "GET", "/todos/abc", "", http.StatusBadRequest},
		{"wrong method", "PUT", "/todos/1", "", http.StatusMethodNotAllowed},
		{"delete", "DELETE", "/todos/1", "", http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("%s %s = %d, want %d", tt.method, tt.path, rec.Code, tt.want)
			}
		})
	}
}
```

```
go test ./...
go run .
Invoke-RestMethod -Method Post -Uri http://localhost:8090/todos -ContentType "application/json" -Body '{"title":"learn go"}'
curl.exe -s -X POST http://localhost:8090/todos -d '{}'
curl.exe -s http://localhost:8090/todos
curl.exe -si http://localhost:8090/todos/1
curl.exe -s http://localhost:8090/todos/99
curl.exe -s http://localhost:8090/todos/abc
curl.exe -si -X PUT http://localhost:8090/todos/1
curl.exe -s -o NUL -w "%{http_code}`n" -X DELETE http://localhost:8090/todos/1
curl.exe -s http://localhost:8090/todos
```

## Level 4: MiniShop (Shoptaho 4)

### [ ] Lesson 14: MiniShop tour

Folder: MiniShop er `backend`

- **Keno:** Ebar nijer app. Ager 13 ta lesson er prai shob jinish MiniShop backend e ache. Aj kichu likhbe na: chalabe, ekta request er pichone pichone file ghurbe, ar iccha kore bhenge git diye ferabe.
- **Topic:** git diye safety net, `go vet ./...`, `go test ./...`, `docker compose up -d postgres`, env diye config, `go run ./cmd/api`, ekta request er poth: middleware, `ServeMux`, handler, `Store` interface, sqlc, PostgreSQL
- **Lab:** Nije poth dhoro: `POST /api/orders` kon handler e jay, `Store` er kon method dake, ar stock kom thakle kon HTTP status ashe, shudhu file khule khuje ber koro. Uttor: `placeOrder`, `PlaceOrder`, 409. MiniShop na thakle Lesson 13 er todo API te `DELETE /todos/{id}` er poth dhoro.
- **Bhango:** `respond.go` te stock kom hole 409 er jaygay 400 dao: `go test` bole `status = 400, want 409`. `git diff` dekho, `git restore` diye ferao.
- **Note:** MiniShop na thakle ei lesson ta Lesson 13 er todo API diye koro: chalao, ekta request er poth dhoro, ekta status code bodle test bhango, git diye ferao. `Store` interface ar `PostgresStore` mile ja dekhle, setai **repository pattern**; Level 5 e eta protita module er nijer `repository.go`.
- **MiniShop:** Puro lesson tai MiniShop: `handler.go` er `New`, `middleware.go`, `listProducts`, `postgres.go`, `db/queries.sql`
- **Pass:** Na dekhe bolte paro `GET /api/products` kon choyta jayga diye jay, ar ekta file bhenge `git diff` ar `git restore` diye ferate paro
- **Docs:** [Routing enhancements for Go 1.22](https://go.dev/blog/routing-enhancements), [log/slog](https://pkg.go.dev/log/slog), [sqlc documentation](https://docs.sqlc.dev/en/latest/)
- **Page:** [documentation/level-4/14-minishop-tour.html](documentation/level-4/14-minishop-tour.html)

```
cd backend
git init
git add .
git commit -m "before go lessons"
go vet ./...
go test ./...
cd ..
docker compose up -d postgres
cd backend
$env:DB_HOST="localhost"; $env:DB_USER="minishop"; $env:DB_PASSWORD="minishop"; $env:DB_NAME="minishop"
$env:PORT="8090"
go run ./cmd/api
# arekta terminal e:
curl.exe -s "http://localhost:8090/api/products?brand=Sony"
curl.exe -s http://localhost:8090/healthz
```

### [ ] Lesson 15: MiniShop e notun endpoint

Folder: MiniShop er `backend`

- **Keno:** Ebar nijer hate feature: id diye ekta product chaile shudhu sheta ferot debe, `GET /api/products/{id}`. Protita dhap ager kono lesson, ar compiler nijei bole dey porer kon file e hat dite hobe.
- **Topic:** README er "Adding a feature" dhap: `queries.sql` e `:one` query, Docker e sqlc generate, `Store` interface e method, `PostgresStore` e `pgx.ErrNoRows` theke `ErrProductNotFound`, route ar handler, `fakeStore` ar table test, `curl.exe`
- **Lab:** Eki choy dhape arekta endpoint: `GET /api/brands`, jeta shob brand er naam shajiye dey (`SELECT DISTINCT brand FROM products ORDER BY brand;`, `:many`). `fakeStore` e method ar ekta 200 er test row. MiniShop na thakle Lesson 13 er todo API te `PUT /todos/{id}` jog koro.
- **Bhango:** `fakeStore` e method na dile `go build` chup, kintu `go test` bole `missing method GetProduct`. Route e `/api/product/{id}` likhle test e `405, want 200`.
- **MiniShop:** Puro lesson tai MiniShop: `queries.sql`, `internal/db`, `store.go`, `postgres.go`, `handler.go`, `handler_test.go`; noksha nao `deleteProduct` ar `productID` theke
- **Pass:** Docs na dekhe choy dhaper kram ta bolte paro, ar `GET /api/brands` (ba nijer API te ekta notun endpoint) test shoho jog kore commit korte paro
- **Docs:** [sqlc: Getting started with PostgreSQL](https://docs.sqlc.dev/en/latest/tutorials/getting-started-postgresql.html), [pgx: ErrNoRows](https://pkg.go.dev/github.com/jackc/pgx/v5#ErrNoRows), [net/http: ServeMux patterns](https://pkg.go.dev/net/http#hdr-Patterns-ServeMux)
- **Page:** [documentation/level-4/15-minishop-feature.html](documentation/level-4/15-minishop-feature.html)

File `backend/db/queries.sql (add at the end)`:

```
-- name: GetProduct :one
SELECT id, name, brand, category, price_cents, stock, image_url
FROM products
WHERE id = $1;
```

File `backend/internal/repository/store.go (add the second line)`:

```
	ListProducts(ctx context.Context, category, brand string) ([]Product, error)
	GetProduct(ctx context.Context, id int64) (Product, error)
```

File `backend/internal/repository/postgres.go (after ListProducts)`:

```
func (s *PostgresStore) GetProduct(ctx context.Context, id int64) (Product, error) {
	p, err := s.queries.GetProduct(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, fmt.Errorf("%w: id %d", ErrProductNotFound, id)
	}
	return p, err
}
```

File `backend/internal/handler/handler.go`:

```
	mux.HandleFunc("GET /api/products", h.listProducts)
	mux.HandleFunc("GET /api/products/{id}", h.getProduct)

// ...

func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}
	product, err := h.store.GetProduct(r.Context(), id)
	if err != nil {
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, product)
}
```

File `backend/internal/handler/handler_test.go`:

```
func (f fakeStore) GetProduct(_ context.Context, id int64) (repository.Product, error) {
	return repository.Product{ID: id, Name: "Pen"}, f.productErr
}

// ... and in TestProductAdminStatus, next to the "set stock" rows:

		{"get", http.MethodGet, "/api/products/1", "", nil, http.StatusOK},
		{"get unknown product", http.MethodGet, "/api/products/9", "", notFound, http.StatusNotFound},
		{"get bad id", http.MethodGet, "/api/products/abc", "", nil, http.StatusBadRequest},
```

```
docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.31.1 generate
go build ./...
go test -run 'TestProductAdminStatus/get' -v ./internal/handler/
go vet ./...
go test ./...
# server chalu rekhe arekta terminal e:
curl.exe -si http://localhost:8090/api/products/2
curl.exe -s http://localhost:8090/api/products/999
curl.exe -s http://localhost:8090/api/products/abc
Invoke-RestMethod http://localhost:8090/api/products/4
```

## Level 5: MiniShop theke product (Shoptaho 5-6, iccha hole)

Level 1-4 er por, jodi MiniShop ke CodeCanyon er moto bikrir jinish banate chao. Ek ta pattern shob jaygay: migration -> model -> dto -> repository -> service -> handler -> routes -> test. Tairi kathamo `golang/starter` e.

### [ ] Lesson 16: Ek pattern: module

Folder: MiniShop er `backend`

- **Keno:** Ekhon theke protita feature ek chhache: ekta folder, eki naam er file, eki kram. Aj MiniShop er product ar order ke shei chhache anbe. Behaviour ektuo bodlabe na, shudhu code kothay thake sheta bodlay.
- **Topic:** ek feature ek folder: `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go`, test; repository pattern (`Repository` interface), service e niyom ar sentinel error, `httpx` ar `server.Module`, `main.go` shudhu jora, import cycle
- **Lab:** Order module nije banao, product dekhe: eki shat file, purono `PlaceOrder` jay `repository.go` te, `validateOrder` jay `service.go` te.
- **Bhango:** `httpx` theke `minishop/internal/product` import korle `import cycle not allowed`: httpx shobar niche, kauke chene na.
- **MiniShop:** `internal/handler` ar `internal/repository` theke `internal/product`, `internal/order`, `internal/httpx`, `internal/server`, `internal/platform/database`
- **Pass:** Docs na dekhe shat ta file er naam ar kontar kaj ki bolte paro, ar product ar order duto i module e ene `go test ./...` shobuj rekhe commit korte paro
- **Docs:** [Organizing a Go module](https://go.dev/doc/modules/layout), [Package names](https://go.dev/blog/package-names)
- **Page:** [documentation/level-5/16-module-pattern.html](documentation/level-5/16-module-pattern.html)

File `backend/internal/product/repository.go (interface)`:

```
type Repository interface {
	List(ctx context.Context, f Filter) ([]Product, error)
	Get(ctx context.Context, id int64) (Product, error)
	Create(ctx context.Context, p Product) (Product, error)
	// ...
}
```

File `backend/cmd/api/main.go`:

```
products := product.NewHandler(product.NewService(product.NewRepository(pool)))
orders := order.NewHandler(order.NewService(order.NewRepository(pool)))

h := server.New(pool.Ping, hostname, cfg.AppVersion, products, orders)
```

```
git switch -c level-5
go build ./...
go vet ./...
go test ./...
# server chalu kore Lesson 14 er curl abar: uttor hubohu age moto
git add -A
git commit -m "Split backend into product and order modules"
```

### [ ] Lesson 17: GORM: SQL chara query

Folder: MiniShop er `backend`

- **Keno:** Product er database code sqlc theke GORM e jay. SQL file ar generate kora code ar lage na; Go tei chain kore query: `Where`, `Order`, `First`, `Create`. Ar repository pattern er labh chokhe dekhbe: service, handler, test ektuo bodlay na.
- **Topic:** GORM: `gorm.Open` ar pgx pool, `WithContext`, `Where`/`Order`/`Find`/`First`/`Create`/`Delete`, `gorm.ErrRecordNotFound` theke `ErrNotFound`, `RowsAffected`, `Debug()` diye SQL dekha
- **Lab:** `Debug()` diye `List` er SQL dekho category ar brand duto filter shoho. Tarpor `Delete` e nei emon id dile 404 ashe kina dekho (`RowsAffected == 0`).
- **Bhango:** `gorm.ErrRecordNotFound` ke `ErrNotFound` e na bodlale nei emon product e 404 er jaygay 500, log e `record not found`.
- **MiniShop:** `internal/product/repository.go` (GORM), `internal/platform/database/database.go` e `Gorm(pool)`, `main.go`
- **Pass:** `git diff --stat` e service ba handler nei, `curl.exe` e product er pach ta route ager moto uttor dey, ar `Debug()` diye ekta query r SQL dekhate paro
- **Docs:** [GORM: Query](https://gorm.io/docs/query.html), [GORM: Conventions](https://gorm.io/docs/conventions.html), [GORM: Error handling](https://gorm.io/docs/error_handling.html), [GORM: Logger](https://gorm.io/docs/logger.html)
- **Page:** [documentation/level-5/17-gorm.html](documentation/level-5/17-gorm.html)

File `backend/internal/product/repository.go (Get)`:

```
func (r *gormRepository) Get(ctx context.Context, id int64) (Product, error) {
	var p Product
	err := r.db.WithContext(ctx).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, fmt.Errorf("%w: id %d", ErrNotFound, id)
	}
	return p, err
}
```

```
go get gorm.io/gorm gorm.io/driver/postgres
go build ./...
go test ./...
git diff --stat
curl.exe -s "http://localhost:8090/api/products?brand=Sony"
curl.exe -s http://localhost:8090/api/products/999
```

### [ ] Lesson 18: GORM transaction

Folder: MiniShop er `backend`

- **Keno:** Order er database code o GORM e. Ekta order mane koyekta product er stock komano ar order lekha: hoy shob hobe, noyto kichui na. `Transaction`, row lock, ar 20 ta order eksathe eleo stock kokhono shunner niche name na.
- **Topic:** `db.Transaction(func(tx) error)`: nil mane commit, error mane rollback; `clause.Locking{Strength: "UPDATE"}` (`FOR UPDATE`), id r krame lock, `gorm.Expr("stock - ?")`, snapshot JSON, 20 ta order eksathe
- **Lab:** Duto product er emon order dao jar ditiyotay stock nei, tarpor prothomtar stock ager moto ache kina dekho. Tarpor 20 tar test stock 5 diye abar: thik 5 ta 201?
- **Bhango:** Transaction er bhitore `tx` er bodole `r.db` dile request atke jay (nijer lock e), timeout er pore stock kome kintu order nei.
- **MiniShop:** `internal/order/repository.go` (GORM transaction), `main.go`
- **Pass:** 20 ta order eksathe pathiye stock jotota thik totogulo 201 pao, ekta adha-byartho order er pore stock ager moto dekhate paro, ar bolte paro bhitore `r.db` keno bhul
- **Docs:** [GORM: Transactions](https://gorm.io/docs/transactions.html), [PostgreSQL: Explicit locking](https://www.postgresql.org/docs/current/explicit-locking.html)
- **Page:** [documentation/level-5/18-gorm-transaction.html](documentation/level-5/18-gorm-transaction.html)

File `backend/internal/order/repository.go (Place er bhitore)`:

```
err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
	// for each product id, in order:
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error
	// ... check stock, then:
	err = tx.Model(&p).Update("stock", gorm.Expr("stock - ?", qty)).Error
	// ...
	return tx.Create(&order).Error
})
```

```
go test ./...
# body file e rakho, PowerShell e JSON er quote hariye jay
curl.exe -s -X POST http://localhost:8090/api/orders -d "@order.json"
curl.exe -s -Z -X POST -d "@load.json" -w "%{http_code}\n" -o NUL "http://localhost:8090/api/orders?n=[1-20]" |
  Select-String '^\d{3}$' | Group-Object | Select-Object Count, Name
```

### [ ] Lesson 19: Migration: goose

Folder: MiniShop er `backend`

- **Keno:** Schema o ekhon version dhore chole. `schema.sql` ar sqlc chole jay; ashe `migrations/` folder e number deoa choto SQL file. goose kram dhore ekbar kore chalay ar mone rakhe konta hoye geche. Demo data alada, GORM diye.
- **Topic:** goose: `migrations/00001_init.sql` (`-- +goose Up`/`Down`), `go:embed`, `goose.NewProvider` ar `NewPostgresSessionLocker`, `goose_db_version`, alada seed (`product.Seed`), sqlc bad
- **Lab:** `00003_products_name_index.sql` nije lekho (`Up` e index, `Down` e drop), log e "migration applied" ar `goose_db_version` e version 3 dekho.
- **Bhango:** Migration e banan bhul (`CREATE INDX`): app chalu hoy na, `partial migration error`, version ager jaygay thake.
- **MiniShop:** `migrations/`, `internal/platform/migrate`, `internal/product/seed.go`, `main.go`; `db/`, `internal/db`, `sqlc.yaml` muchhe jay
- **Pass:** Ager database e app chaliye `goose_db_version` dekhate paro, ekta notun migration jog kore log e "migration applied" pao, ar bolte paro chole jaoa file keno bodlabe na
- **Docs:** [goose (README)](https://github.com/pressly/goose), [goose package](https://pkg.go.dev/github.com/pressly/goose/v3), [Go: embed](https://pkg.go.dev/embed)
- **Page:** [documentation/level-5/19-migration.html](documentation/level-5/19-migration.html)

File `backend/migrations/00002_products_brand_index.sql`:

```
-- +goose Up
-- The shop filters by brand on every click.
CREATE INDEX products_brand_idx ON products (brand);

-- +goose Down
DROP INDEX products_brand_idx;
```

File `backend/migrations/embed.go`:

```
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
```

```
go get github.com/pressly/goose/v3
git mv db/schema.sql migrations/00001_init.sql
git rm -r -q db internal/db sqlc.yaml
go mod tidy
go run ./cmd/api -migrate
docker compose exec postgres psql -U minishop -d minishop -c "SELECT version_id, is_applied FROM goose_db_version ORDER BY id;"
```

### [ ] Lesson 20: Validation: 422

Folder: MiniShop er `backend`

- **Keno:** Input check hate lekha `if` er bodole dto r tag e: `validate:"required,max=100"`. Ekta helper body pore, porishkar kore, tag milay; bhul hole 422 ar protita field er nijer message. Service e thake shudhu asol business niyom.
- **Topic:** `go-playground/validator/v10`: dto r `validate` tag (`required`, `max`, `gte`, `dive`, `omitempty`), `Normalize()`, `httpx.DecodeValid`, JSON er naam, bhanga JSON 400, bhul value 422 ar `fields`
- **Lab:** `CreateRequest` er `Category` te `oneof=...` tag diye shudhu seed er chena category nao, `message()` e `oneof` er jonno porar moto lekha, test e ekta 422 er row.
- **Bhango:** Tag e banan bhul (`requird`): `go build` chup, `go test` e `panic: Undefined validation function 'requird'`.
- **MiniShop:** `internal/httpx/validate.go`, duto module er `dto.go`, handler e `DecodeValid`, service theke purono check bad
- **Pass:** Tinta bhul shoho ekta body pathiye 422 e tinta `fields` pao, bhanga JSON e 400, ar bolte paro kon niyom tag e ar konta service e jay
- **Docs:** [validator v10](https://pkg.go.dev/github.com/go-playground/validator/v10), [HTTP 422 Unprocessable Content](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/422), [Laravel: Validation error response](https://laravel.com/docs/validation#validation-error-response-format)
- **Page:** [documentation/level-5/20-validation.html](documentation/level-5/20-validation.html)

File `backend/internal/product/dto.go`:

```
type CreateRequest struct {
	Name       string `json:"name" validate:"required,max=100"`
	PriceCents int64  `json:"price_cents" validate:"gte=0,lte=10000000"`
	// ...
}
```

File `backend/internal/product/handler.go (create)`:

```
var req CreateRequest
if !httpx.DecodeValid(w, r, &req) {
	return
}
```

```
go get github.com/go-playground/validator/v10
go test ./...
curl.exe -s -X POST http://localhost:8090/api/products -d '{}'
curl.exe -si -X POST http://localhost:8090/api/products -d "@bad-product.json"
```

### [ ] Lesson 21: Pagination ar sort

Folder: MiniShop er `backend` ar `frontend`

- **Keno:** List ar shob row ekbare dey na. `?page=2&per_page=20` diye ek pata, `?sort=price_cents&order=desc` diye kram, ar uttore `data` er pashe `meta`: mot koto, shesh pata konta. Laravel er paginate er moto eki naam.
- **Topic:** `?page=&per_page=&sort=&order=`, `httpx.ParsePage`, generic `httpx.Page[T]` ar `meta`, GORM `Scopes`, `Count`, `Offset`/`Limit`, sort whitelist ar `clause.OrderByColumn`, frontend e `.data`
- **Lab:** Order er list e `?sort=` jog koro (`created_at`, `total_cents`), whitelist ar `clause.OrderByColumn` diye. Frontend er Orders tab e `meta.last_page` diye "ager, porer" button.
- **Bhango:** Whitelist ar `clause.Column` shoriye `Order(q.Sort)` dile `sort=(SELECT 1 FROM pg_sleep(3))` shotti database e chole: SQL injection.
- **MiniShop:** `internal/httpx/page.go`, duto module er list, frontend er `lib/types.ts` ar `lib/api.ts`
- **Pass:** `?page=2&per_page=2&sort=price_cents&order=desc` e thik 3 ar 4 number product ar thik `meta` pao, `sort=password` e 400, ar bolte paro sort e whitelist keno lage kintu category te na
- **Docs:** [GORM: Scopes](https://gorm.io/docs/scopes.html), [GORM: Security](https://gorm.io/docs/security.html), [Laravel: Paginating API responses](https://laravel.com/docs/pagination#converting-results-to-json)
- **Page:** [documentation/level-5/21-pagination.html](documentation/level-5/21-pagination.html)

File `backend/internal/product/handler.go (list er shesh)`:

```
products, total, err := h.svc.List(r.Context(), lq)
// ...
httpx.JSON(w, http.StatusOK, httpx.NewPage(products, page, total))
```

```
curl.exe -s "http://localhost:8090/api/products?per_page=3"
curl.exe -s "http://localhost:8090/api/products?sort=price_cents&order=desc&per_page=2&page=2"
curl.exe -s "http://localhost:8090/api/products?sort=password"
# frontend folder e:
pnpm build
```

### [ ] Lesson 22: Admin login: JWT

Folder: MiniShop er `backend` ar `frontend`

- **Keno:** Ekhon je keu product muchhte pare. Ei lesson e `auth` module: `admins` table, bcrypt password, login korle JWT token, ar `RequireAdmin` middleware jeta lekhar route ar order list pahara dey. Prothom admin ashe `.env` theke, CodeCanyon item er "default login" er moto.
- **Topic:** `auth` module: `admins` migration, bcrypt hash, `golang-jwt/jwt/v5` (HS256), `POST /api/auth/login`, `RequireAdmin` ar `httpx.Middleware`, `ADMIN_EMAIL`/`ADMIN_PASSWORD` theke seed, frontend e `AdminGate` ar proxy te `authorization`
- **Lab:** `GET /api/auth/me`: token theke admin id niye email ferot dao (repository te `ByID`). Route `h.admin(...)` diye morao, test e token chara 401.
- **Bhango:** `JWT_TTL=2s`: eki token prothome 200, 3 second pore 401, log e `token is expired`.
- **MiniShop:** `migrations/00003_admins.sql`, `internal/auth`, `config.go`, product ar order er routes; frontend er `lib/auth.ts`, `lib/api.ts`, proxy route, `components/admin-gate.tsx`
- **Pass:** Token chara DELETE e 401, login kore paoa token diye stock bodlate paro, bodlano ar meyad shesh token e 401 dekhate paro, ar frontend e Orders login chay
- **Docs:** [golang-jwt v5](https://pkg.go.dev/github.com/golang-jwt/jwt/v5), [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt), [Introduction to JSON Web Tokens](https://jwt.io/introduction), [OWASP: Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- **Page:** [documentation/level-5/22-admin-auth.html](documentation/level-5/22-admin-auth.html)

File `backend/internal/product/routes.go`:

```
mux.HandleFunc("GET /api/products", h.list)
mux.HandleFunc("POST /api/products", h.admin(h.create))
mux.HandleFunc("DELETE /api/products/{id}", h.admin(h.delete))
```

File `backend/cmd/api/main.go`:

```
authSvc := auth.NewService(auth.NewRepository(db), cfg.JWTSecret, cfg.JWTTTL)
admin := authSvc.RequireAdmin
products := product.NewHandler(product.NewService(product.NewRepository(db)), admin)
```

```
go get github.com/golang-jwt/jwt/v5 golang.org/x/crypto
$env:JWT_SECRET = "dev-only-secret-change-me-0123456789abcdef"
$env:ADMIN_PASSWORD = "admin12345"
go run ./cmd/api
# arekta terminal e:
$token = (curl.exe -s -X POST http://localhost:8090/api/auth/login -d "@login.json" | ConvertFrom-Json).token
curl.exe -s "http://localhost:8090/api/orders?per_page=1" -H "Authorization: Bearer $token"
```

### [ ] Lesson 23: .env ar Swagger docs

Folder: MiniShop er `backend`

- **Keno:** Buyer er prothom duto proshno: "kothay ki boshabo" ar "API ta ki ki kore". Prothomtar uttor `.env.example`, ar `.env` thakle app nijei pore. Ditiyotar uttor Swagger: handler er oporer comment theke `swag init` docs banay, `/docs/` e chaliye dekhar pata.
- **Topic:** `godotenv.Load()` (asol env age), `.env.example`, `.gitignore` e `.env`, swag annotation (`@Summary`, `@Param`, `@Success`, `@Security`, `@Router`), `swag init --pdl 3`, `httpx.ErrorResponse`, `server.Docs()`, `DOCS_ENABLED`
- **Lab:** Order er `list` ar `place` er annotation nije lekho, `swag init` chalao, `/docs/` e Authorize diye `GET /api/orders` chalao.
- **Bhango:** Annotation e type er banan bhul (`product.Prodcut`): `swag init` thame `cannot find type definition`, exit 1.
- **MiniShop:** `config.go` (godotenv, `DOCS_ENABLED`), `.env.example`, shob handler er annotation, `docs/`, `internal/server/docs.go`, `main.go`
- **Pass:** `.env` theke server chalate paro, `.env` chara chalale ki ki nei ta eksathe dekho, `/docs/` e login kore Authorize diye ekta admin route chalao, ar `DOCS_ENABLED=false` e 404 pao
- **Docs:** [swaggo/swag: Declarative comments](https://github.com/swaggo/swag#declarative-comments-format), [godotenv](https://pkg.go.dev/github.com/joho/godotenv), [OpenAPI: What is OpenAPI?](https://www.openapis.org/what-is-openapi), [The Twelve-Factor App: Config](https://12factor.net/config)
- **Page:** [documentation/level-5/23-config-docs.html](documentation/level-5/23-config-docs.html)

File `backend/internal/product/handler.go (get er opore)`:

```
// get godoc
//
//	@Summary	Get one product
//	@Tags		products
//	@Param		id	path		int	true	"Product id"
//	@Success	200	{object}	product.Product
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/products/{id} [get]
```

```
go get github.com/joho/godotenv github.com/swaggo/http-swagger/v2
go install github.com/swaggo/swag/cmd/swag@v1.16.6
Copy-Item .env.example .env
swag init -d ./cmd/api -g main.go --pdl 3 --parseInternal -o docs
go run ./cmd/api
# browser e: http://localhost:8090/docs/
```

### [ ] Lesson 24: Release ar starter

Folder: MiniShop er `backend`, ar ei repo r `golang/starter`

- **Keno:** Shesh dhap: bikrir moto kore bandha. Binary nijer version jane, `make` diye test, docs, Linux ar Windows binary, Docker image; sathe buyer er README ar CHANGELOG. Tarpor ei shob kichu ekta khali `starter` e, jeta copy kore naam bodlalei porer project shuru.
- **Topic:** `-ldflags "-X main.version=1.0.0"` ar `-version`, Makefile, Linux ar Windows binary, Docker `ARG VERSION`, CHANGELOG (Keep a Changelog, SemVer), buyer README, bikrir ager checklist, `golang/starter` theke notun project
- **Lab:** Starter theke `notes` name notun project: `internal/task` copy kore `note` module (title, body), migration shoho, README r recipe dhore, sheshe `make test`.
- **Bhango:** Shudhu `go mod edit -module shopapi`, import na bodlale `package starter/internal/auth is not in std`.
- **MiniShop:** `main.go` (`version`, `-version`), `Dockerfile`, `Makefile`, `CHANGELOG.md`, `README.md`; ar ei repo r `golang/starter`
- **Pass:** `-version` dile tomar deoa number dekhay emon Linux ar Windows binary banate paro, CHANGELOG e 1.0.0 lekho, ar starter theke notun naam er project baniye login kore ekta task jog korte paro
- **Docs:** [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), [Semantic Versioning](https://semver.org/), [Go: cmd/link (-X flag)](https://pkg.go.dev/cmd/link)
- **Page:** [documentation/level-5/24-release-starter.html](documentation/level-5/24-release-starter.html)

File `backend/cmd/api/main.go`:

```
// version is stamped in at build time:
//
//	go build -ldflags "-X main.version=1.0.0" ./cmd/api
var version = "dev"
```

```
make help
make test build VERSION=1.0.0
./dist/minishop-api-linux-amd64 -version
make docker VERSION=1.0.0
# notun project, starter theke:
go mod edit -module shopapi
go build ./... ; go test ./...
```
## Er por (dorkar hole)

- [ ] MiniShop ke Kubernetes e: Kubernetes roadmap, Lesson 1 theke ([shekho](../k8s/roadmap.html))
- [ ] Go app er choto, nirapod image: Docker roadmap er Lesson 9 ([shekho](../docker/roadmap.html#lesson-9))
- [ ] Push korlei `go test`: CI/CD roadmap er Lesson 2 ([shekho](../cicd/roadmap.html#lesson-2))
- [ ] Database roadmap: SQL, index, transaction, MiniShop er DB ([shekho](../database/roadmap.html))
- [ ] Generics ar ektu gobhire: type parameter, constraint ([shekho](https://go.dev/doc/tutorial/generics))
- [ ] Iterator: `range` diye nijer function er opor loop ([shekho](https://go.dev/blog/range-functions))
- [ ] `encoding/json/v2`: Go 1.27 er notun JSON ([shekho](https://go.dev/doc/jsonv2-migration))
- [ ] Profiling: `pprof` diye kothay shomoy jay ([shekho](https://go.dev/doc/diagnostics))

## Shob shomoy kaje lagbe

- [A Tour of Go: browser e chaliye shekha](https://go.dev/tour/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Standard library (pkg.go.dev)](https://pkg.go.dev/std)
- [Go 1.27 release notes](https://go.dev/doc/go1.27)
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests)
- [Go Playground: install chara chalao](https://go.dev/play/)
