# 📝 Go Cheatsheet - Быстрая справка по синтаксису

> Краткий справочник по основным конструкциям языка Go с примерами

---

## 📦 Пакеты и импорты

```go
// Объявление пакета (каждый файл начинается с package)
package main

// Импорт одного пакета
import "fmt"

// Импорт нескольких пакетов
import (
    "fmt"
    "time"
    "strings"
)

// Алиасы для пакетов
import (
    f "fmt"                    // Теперь можно использовать f.Println()
    . "math"                   // Импорт в текущий namespace (не рекомендуется!)
    _ "github.com/lib/pq"      // Импорт только для side effects (init функции)
)
```

---

## 🔤 Переменные и константы

### Объявление переменных

```go
// Полное объявление с типом
var name string = "John"

// Тип выводится автоматически (type inference)
var age = 25

// Объявление без инициализации (zero value)
var count int        // 0
var message string   // ""
var isActive bool    // false
var ptr *int         // nil

// Множественное объявление
var (
    firstName string = "John"
    lastName  string = "Doe"
    userAge   int    = 30
)

// Короткое объявление (только внутри функций!)
username := "admin"          // string
score := 100                 // int
price := 19.99              // float64
isValid := true             // bool

// Множественное присваивание
x, y := 10, 20
name, age := "Alice", 25

// Игнорирование значений с помощью _
result, _ := someFunction()  // Игнорируем второе возвращаемое значение
```

### Константы

```go
// Обычные константы
const Pi = 3.14159
const AppName = "MyApp"

// Группа констант
const (
    StatusOK       = 200
    StatusNotFound = 404
    StatusError    = 500
)

// iota - автоинкремент для констант
const (
    Sunday = iota    // 0
    Monday           // 1
    Tuesday          // 2
    Wednesday        // 3
    Thursday         // 4
    Friday           // 5
    Saturday         // 6
)

// Использование iota для битовых флагов
const (
    Read = 1 << iota  // 1 (001)
    Write             // 2 (010)
    Execute           // 4 (100)
)
```

---

## 🎯 Типы данных

### Базовые типы

```go
// Целые числа
var i8 int8      // -128 to 127
var i16 int16    // -32768 to 32767
var i32 int32    // -2^31 to 2^31-1
var i64 int64    // -2^63 to 2^63-1
var i int        // зависит от платформы (32 или 64 бита)

var u8 uint8     // 0 to 255 (синоним: byte)
var u16 uint16   // 0 to 65535
var u32 uint32   // 0 to 4294967295
var u64 uint64   // 0 to 2^64-1
var u uint       // зависит от платформы

// Числа с плавающей точкой
var f32 float32  // 32-бит
var f64 float64  // 64-бит (по умолчанию для литералов)

// Комплексные числа
var c64 complex64
var c128 complex128

// Строки и символы
var s string     // строка (immutable, UTF-8)
var r rune       // синоним int32, представляет Unicode code point
var b byte       // синоним uint8

// Булевы значения
var flag bool    // true или false
```

### Zero values (значения по умолчанию)

```go
var i int        // 0
var f float64    // 0.0
var b bool       // false
var s string     // "" (пустая строка)
var p *int       // nil
var slice []int  // nil
var m map[string]int  // nil
var fn func()    // nil
```

---

## 🔢 Операторы

### Арифметические

```go
x := 10 + 5      // Сложение: 15
x = 10 - 5       // Вычитание: 5
x = 10 * 5       // Умножение: 50
x = 10 / 5       // Деление: 2
x = 10 % 3       // Остаток от деления: 1

x++              // Инкремент (только postfix!)
x--              // Декремент (только postfix!)
```

### Сравнение

```go
a == b           // Равно
a != b           // Не равно
a < b            // Меньше
a <= b           // Меньше или равно
a > b            // Больше
a >= b           // Больше или равно
```

### Логические

```go
a && b           // Логическое И (AND)
a || b           // Логическое ИЛИ (OR)
!a               // Логическое НЕ (NOT)
```

### Битовые

```go
a & b            // Битовое И
a | b            // Битовое ИЛИ
a ^ b            // Битовое XOR
a &^ b           // Bit clear (AND NOT)
a << 2           // Сдвиг влево
a >> 2           // Сдвиг вправо
```

---

## 📋 Коллекции

### Arrays (массивы - фиксированный размер)

```go
// Объявление
var arr [5]int                    // [0 0 0 0 0]
var arr2 = [3]string{"a", "b", "c"}
arr3 := [...]int{1, 2, 3}        // Размер вычисляется автоматически

// Доступ к элементам
arr[0] = 10
value := arr[0]

// Длина массива
len(arr)  // 5

// Итерация
for i := 0; i < len(arr); i++ {
    fmt.Println(arr[i])
}

// Итерация с range
for index, value := range arr {
    fmt.Printf("arr[%d] = %d\n", index, value)
}
```

### Slices (срезы - динамический размер)

```go
// Создание slice
var slice []int                   // nil slice
slice := []int{1, 2, 3, 4, 5}    // slice literal
slice := make([]int, 5)          // длина 5, capacity 5
slice := make([]int, 5, 10)      // длина 5, capacity 10

// Операции
slice = append(slice, 6)         // Добавить элемент
slice = append(slice, 7, 8, 9)   // Добавить несколько элементов
slice = append(slice, otherSlice...)  // Добавить другой slice

len(slice)                        // Текущая длина
cap(slice)                        // Capacity (вместимость)

// Slicing (нарезка)
s := []int{1, 2, 3, 4, 5}
s[1:3]      // [2, 3] - элементы с индекса 1 до 2 (3 не включается)
s[:3]       // [1, 2, 3] - с начала до индекса 2
s[2:]       // [3, 4, 5] - с индекса 2 до конца
s[:]        // [1, 2, 3, 4, 5] - весь slice

// Копирование
dest := make([]int, len(source))
copy(dest, source)
```

### Maps (словари)

```go
// Создание map
var m map[string]int              // nil map (нельзя записывать!)
m := make(map[string]int)         // Пустой map
m := map[string]int{              // Map literal
    "apple":  5,
    "orange": 3,
}

// Операции
m["banana"] = 10                  // Установить значение
value := m["apple"]               // Получить значение (0 если ключа нет)

// Проверка существования ключа
value, exists := m["apple"]
if exists {
    fmt.Println("Found:", value)
}

// Удаление
delete(m, "apple")

// Длина
len(m)

// Итерация
for key, value := range m {
    fmt.Printf("%s: %d\n", key, value)
}
```

---

## 🎮 Управляющие конструкции

### if-else

```go
// Базовый if
if x > 10 {
    fmt.Println("x больше 10")
}

// if-else
if x > 10 {
    fmt.Println("x > 10")
} else {
    fmt.Println("x <= 10")
}

// if-else if-else
if x > 10 {
    fmt.Println("x > 10")
} else if x > 5 {
    fmt.Println("5 < x <= 10")
} else {
    fmt.Println("x <= 5")
}

// if с инициализацией (переменная доступна только в блоке if)
if err := someFunction(); err != nil {
    fmt.Println("Error:", err)
}
```

### switch

```go
// Базовый switch
switch day {
case "Monday":
    fmt.Println("Понедельник")
case "Tuesday":
    fmt.Println("Вторник")
default:
    fmt.Println("Другой день")
}

// Множественные условия в case
switch day {
case "Saturday", "Sunday":
    fmt.Println("Выходной")
default:
    fmt.Println("Будний день")
}

// Switch без условия (как if-else chain)
switch {
case score >= 90:
    fmt.Println("A")
case score >= 80:
    fmt.Println("B")
case score >= 70:
    fmt.Println("C")
default:
    fmt.Println("F")
}

// Switch с инициализацией
switch result := calculate(); result {
case 0:
    fmt.Println("Zero")
default:
    fmt.Println("Non-zero")
}

// Type switch (для интерфейсов)
switch v := i.(type) {
case int:
    fmt.Printf("Integer: %d\n", v)
case string:
    fmt.Printf("String: %s\n", v)
default:
    fmt.Printf("Unknown type\n")
}
```

### for (единственный цикл в Go!)

```go
// Классический for
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// Аналог while
i := 0
for i < 10 {
    fmt.Println(i)
    i++
}

// Бесконечный цикл
for {
    // бесконечно
    if condition {
        break  // выход из цикла
    }
}

// range для slice
nums := []int{1, 2, 3, 4, 5}
for index, value := range nums {
    fmt.Printf("nums[%d] = %d\n", index, value)
}

// Игнорирование index
for _, value := range nums {
    fmt.Println(value)
}

// Только index
for index := range nums {
    fmt.Println(index)
}

// range для map
m := map[string]int{"a": 1, "b": 2}
for key, value := range m {
    fmt.Printf("%s: %d\n", key, value)
}

// range для string (итерация по runes)
for index, runeValue := range "Hello" {
    fmt.Printf("%d: %c\n", index, runeValue)
}

// break и continue
for i := 0; i < 10; i++ {
    if i == 5 {
        continue  // пропустить итерацию
    }
    if i == 8 {
        break     // выйти из цикла
    }
    fmt.Println(i)
}
```

---

## 🔧 Функции

### Базовое объявление

```go
// Функция без параметров и возврата
func sayHello() {
    fmt.Println("Hello!")
}

// Функция с параметрами
func greet(name string) {
    fmt.Printf("Hello, %s!\n", name)
}

// Функция с возвратом
func add(a int, b int) int {
    return a + b
}

// Сокращенная запись для одинаковых типов
func add(a, b int) int {
    return a + b
}

// Множественный возврат
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Именованные возвращаемые значения
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // "naked return" - возвращает x и y
}

// Variadic функции (переменное количество аргументов)
func sum(nums ...int) int {
    total := 0
    for _, num := range nums {
        total += num
    }
    return total
}

// Вызов: sum(1, 2, 3, 4, 5)
```

### Функции как значения

```go
// Присваивание функции переменной
add := func(a, b int) int {
    return a + b
}
result := add(3, 5)

// Функция как параметр
func apply(fn func(int, int) int, a, b int) int {
    return fn(a, b)
}

result := apply(add, 10, 20)

// Замыкания (closures)
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

c := counter()
fmt.Println(c())  // 1
fmt.Println(c())  // 2
fmt.Println(c())  // 3
```

### Defer

```go
// defer откладывает выполнение до выхода из функции
func example() {
    defer fmt.Println("3 - Выполнится последним")
    fmt.Println("1 - Выполнится первым")
    fmt.Println("2 - Выполнится вторым")
}
// Output: 1, 2, 3

// Множественные defer выполняются в LIFO порядке
func multipleDefers() {
    defer fmt.Println("1")
    defer fmt.Println("2")
    defer fmt.Println("3")
}
// Output: 3, 2, 1

// Типичное использование - закрытие ресурсов
func readFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close()  // Закроется автоматически при выходе

    // Работа с файлом...
    return nil
}
```

---

## 🏗 Структуры (Structs)

### Объявление и создание

```go
// Объявление структуры
type Person struct {
    Name string
    Age  int
}

// Создание экземпляров
p1 := Person{Name: "Alice", Age: 30}
p2 := Person{"Bob", 25}  // По порядку полей (не рекомендуется)
p3 := Person{Name: "Charlie"}  // Age будет 0 (zero value)

// Указатель на структуру
p4 := &Person{Name: "David", Age: 35}

// Доступ к полям
fmt.Println(p1.Name)
p1.Age = 31

// Через указатель (автоматическая разыменовка)
p4.Name = "Dave"  // вместо (*p4).Name
```

### Встроенные поля (Embedding)

```go
type Address struct {
    City    string
    Country string
}

type Employee struct {
    Name    string
    Address // Встроенное поле (embedding)
}

e := Employee{
    Name: "Alice",
    Address: Address{
        City:    "London",
        Country: "UK",
    },
}

// Прямой доступ к полям встроенной структуры
fmt.Println(e.City)     // "London" - короткая запись
fmt.Println(e.Address.City)  // Тоже работает
```

### Методы

```go
// Метод с value receiver
func (p Person) Greet() {
    fmt.Printf("Hello, I'm %s\n", p.Name)
}

// Метод с pointer receiver (может изменять структуру)
func (p *Person) HaveBirthday() {
    p.Age++
}

// Использование
alice := Person{Name: "Alice", Age: 30}
alice.Greet()           // Hello, I'm Alice
alice.HaveBirthday()
fmt.Println(alice.Age)  // 31
```

### Теги (Tags)

```go
type User struct {
    ID        int    `json:"id" db:"user_id"`
    Username  string `json:"username" db:"username"`
    Email     string `json:"email" db:"email"`
    Password  string `json:"-" db:"password"`  // "-" скрывает поле в JSON
}

// Теги используются при сериализации/десериализации
user := User{ID: 1, Username: "alice", Email: "alice@example.com"}
jsonData, _ := json.Marshal(user)
// {"id":1,"username":"alice","email":"alice@example.com"}
```

---

## 🔌 Интерфейсы

### Объявление и реализация

```go
// Интерфейс
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Структуры, реализующие интерфейс
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// Использование
func printShapeInfo(s Shape) {
    fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

r := Rectangle{Width: 10, Height: 5}
c := Circle{Radius: 7}
printShapeInfo(r)
printShapeInfo(c)
```

### Пустой интерфейс

```go
// interface{} (или any в Go 1.18+) - может хранить любой тип
var i interface{}
i = 42
i = "hello"
i = true

// Type assertion
var value interface{} = "hello"
str := value.(string)        // Получить string (panic если не string!)
str, ok := value.(string)    // Безопасный вариант (ok = true/false)

if str, ok := value.(string); ok {
    fmt.Println("String:", str)
}
```

### Популярные стандартные интерфейсы

```go
// io.Reader
type Reader interface {
    Read(p []byte) (n int, err error)
}

// io.Writer
type Writer interface {
    Write(p []byte) (n int, err error)
}

// fmt.Stringer (используется fmt.Println)
type Stringer interface {
    String() string
}

// error
type error interface {
    Error() string
}
```

---

## ⚠️ Обработка ошибок

### Базовая обработка

```go
// Функция, возвращающая ошибку
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Проверка ошибки
result, err := divide(10, 0)
if err != nil {
    fmt.Println("Error:", err)
    return
}
fmt.Println("Result:", result)
```

### Создание ошибок

```go
// Простая ошибка
err := errors.New("something went wrong")

// Форматированная ошибка
err := fmt.Errorf("user %s not found", username)

// Wrapping ошибок (Go 1.13+)
err := fmt.Errorf("failed to read file: %w", originalErr)
```

### Кастомные ошибки

```go
// Структура ошибки
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// Использование
func validateAge(age int) error {
    if age < 0 {
        return &ValidationError{
            Field:   "age",
            Message: "must be positive",
        }
    }
    return nil
}
```

### errors.Is и errors.As (Go 1.13+)

```go
var ErrNotFound = errors.New("not found")

func findUser(id int) error {
    return fmt.Errorf("user lookup failed: %w", ErrNotFound)
}

// errors.Is - проверка типа ошибки
err := findUser(123)
if errors.Is(err, ErrNotFound) {
    fmt.Println("User not found")
}

// errors.As - извлечение конкретного типа ошибки
var validationErr *ValidationError
if errors.As(err, &validationErr) {
    fmt.Printf("Validation failed: %s\n", validationErr.Field)
}
```

---

## 🚀 Goroutines и каналы

### Goroutines

```go
// Запуск goroutine
go myFunction()
go func() {
    fmt.Println("Anonymous goroutine")
}()

// Пример
func say(s string) {
    for i := 0; i < 3; i++ {
        fmt.Println(s)
        time.Sleep(100 * time.Millisecond)
    }
}

go say("hello")
go say("world")
time.Sleep(1 * time.Second)  // Ждем завершения goroutines
```

### Каналы (Channels)

```go
// Создание канала
ch := make(chan int)           // Небуферизованный
ch := make(chan int, 10)       // Буферизованный (capacity 10)

// Отправка в канал
ch <- 42

// Получение из канала
value := <-ch

// Закрытие канала
close(ch)

// Проверка закрытия
value, ok := <-ch
if !ok {
    fmt.Println("Channel closed")
}

// Итерация по каналу (до закрытия)
for value := range ch {
    fmt.Println(value)
}
```

### Select

```go
// Ожидание нескольких каналов
select {
case msg := <-ch1:
    fmt.Println("Received from ch1:", msg)
case msg := <-ch2:
    fmt.Println("Received from ch2:", msg)
case ch3 <- value:
    fmt.Println("Sent to ch3")
default:
    fmt.Println("No communication")
}

// Timeout с select
select {
case msg := <-ch:
    fmt.Println("Received:", msg)
case <-time.After(1 * time.Second):
    fmt.Println("Timeout")
}
```

### Синхронизация

```go
// sync.WaitGroup
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Printf("Worker %d started\n", id)
        time.Sleep(1 * time.Second)
        fmt.Printf("Worker %d done\n", id)
    }(i)
}

wg.Wait()  // Ждать завершения всех goroutines
fmt.Println("All workers done")

// sync.Mutex
var (
    counter int
    mu      sync.Mutex
)

func increment() {
    mu.Lock()
    defer mu.Unlock()
    counter++
}
```

---

## 🎯 Идиомы Go

### Проверка ошибок

```go
// ✅ Правильно
if err := doSomething(); err != nil {
    return err
}

// ❌ Неправильно (не игнорируйте ошибки!)
doSomething()
```

### Defer для cleanup

```go
// ✅ Правильно
func processFile(filename string) error {
    f, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer f.Close()  // Закроется автоматически

    // Работа с файлом...
    return nil
}
```

### Guard clauses

```go
// ✅ Правильно - ранний выход
func validate(user *User) error {
    if user == nil {
        return errors.New("user is nil")
    }
    if user.Name == "" {
        return errors.New("name is required")
    }
    // Основная логика...
    return nil
}

// ❌ Неправильно - глубокая вложенность
func validate(user *User) error {
    if user != nil {
        if user.Name != "" {
            // Основная логика...
            return nil
        } else {
            return errors.New("name is required")
        }
    } else {
        return errors.New("user is nil")
    }
}
```

### Accept interfaces, return structs

```go
// ✅ Правильно
func ProcessData(r io.Reader) (*Result, error) {
    // ...
}

// ❌ Неправильно (слишком конкретный параметр)
func ProcessData(f *os.File) (*Result, error) {
    // ...
}
```

---

## 📌 Полезные стандартные пакеты

```go
import (
    "fmt"           // Форматированный ввод-вывод
    "strings"       // Работа со строками
    "time"          // Время и даты
    "encoding/json" // JSON
    "io"            // I/O примитивы
    "os"            // ОС функции
    "net/http"      // HTTP клиент и сервер
    "context"       // Context для cancellation
    "errors"        // Ошибки
    "sync"          // Синхронизация
)
```

---

**Это основные конструкции Go! Используйте этот cheatsheet как quick reference во время разработки.**

**Следующий шаг:** Изучите [паттерны проектирования в Go](./patterns.md)
