# Go 反射 Demo

## 简介

演示 Go 语言中的反射（Reflection）机制，运行时检查和操作对象。

## 基本原理

reflect 包提供运行时类型检查和能力。reflect.Value 和 reflect.Type 是核心类型。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-reflection-demo
go run main.go
```

## 教程

### 获取类型和值

```go
var x float64 = 3.14
v := reflect.ValueOf(x)
t := reflect.TypeOf(x)
fmt.Printf("值: %v, 类型: %v\n", v, t)
```

### 修改值

```go
p := reflect.ValueOf(&x)
p = p.Elem() // 获取指针指向的值
if p.CanSet() {
    p.SetFloat(2.71)
}
```

### 遍历结构体

```go
t := reflect.TypeOf(person)
for i := 0; i < t.NumField(); i++ {
    field := t.Field(i)
    fmt.Printf("字段: %s, 类型: %v, Tag: %s\n",
        field.Name, field.Type, field.Tag.Get("json"))
}
```

### 要点

1. 反射可以动态创建和修改对象
2. 修改值需要指针和 Elem
3. 标签用于元数据
4. 谨慎使用，性能较差
