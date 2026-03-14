package main

import (
	"fmt"
	"reflect"
)

// 演示 Go 语言的反射（Reflection）

type Person struct {
	Name string `json:"name" db:"person_name"`
	Age  int    `json:"age"`
}

// 方法
func (p Person) SayHello(msg string) string {
	return fmt.Sprintf("%s 说: %s", p.Name, msg)
}

// 私有方法（无法通过反射调用）
func (p Person) secret() string {
	return "私有方法"
}

func main() {
	// ========== 基本类型反射 ==========
	fmt.Println("=== 基本类型反射 ===")

	var x float64 = 3.14
	v := reflect.ValueOf(x) // 获取 reflect.Value
	fmt.Printf("值: %v, 类型: %v, 种类: %v\n", v, v.Type(), v.Kind())

	// 获取指针的值
	p := reflect.ValueOf(&x)
	fmt.Printf("指针类型: %v, 种类: %v\n", p.Type(), p.Kind())

	// 修改值（需要使用指针）
	if p.CanSet() {
		fmt.Println("不可直接修改")
	}
	p = p.Elem() // 获取指针指向的值
	if p.CanSet() {
		p.SetFloat(2.71)
		fmt.Printf("修改后的值: %v\n", x)
	}

	// ========== 结构体反射 ==========
	fmt.Println("\n=== 结构体反射 ===")

	person := Person{Name: "张三", Age: 25}
	t := reflect.TypeOf(person)

	fmt.Printf("类型名称: %s\n", t.Name())
	fmt.Printf("字段数量: %d\n", t.NumField())

	// 遍历字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Printf("字段 %d: 名称=%s, 类型=%v, Tag=%s\n",
			i, field.Name, field.Type, field.Tag)
	}

	// 获取值
	v = reflect.ValueOf(person)
	for i := 0; i < t.NumField(); i++ {
		fieldValue := v.Field(i)
		fmt.Printf("字段 %s 的值: %v\n", t.Field(i).Name, fieldValue)
	}

	// ========== 方法反射 ==========
	fmt.Println("\n=== 方法反射 ===")

	pv := reflect.ValueOf(person)
	fmt.Printf("方法数量: %d\n", pv.NumMethod())

	// 调用方法（按方法名）
	method := pv.MethodByName("SayHello")
	if method.IsValid() {
		args := []reflect.Value{reflect.ValueOf("你好")}
		result := method.Call(args)
		fmt.Printf("调用结果: %v\n", result[0])
	}

	// ========== 动态创建结构体 ==========
	fmt.Println("\n=== 动态创建 ===")

	// 创建新的结构体实例
	newPerson := reflect.New(t).Interface()
	fmt.Printf("新创建的类型: %T\n", newPerson)

	// 设置字段
	npv := reflect.ValueOf(newPerson).Elem()
	nameField := npv.FieldByName("Name")
	if nameField.IsValid() && nameField.CanSet() {
		nameField.SetString("李四")
	}
	ageField := npv.FieldByName("Age")
	if ageField.IsValid() && ageField.CanSet() {
		ageField.SetInt(30)
	}
	fmt.Printf("新对象: %+v\n", newPerson)

	// ========== 标签处理 ==========
	fmt.Println("\n=== 标签处理 ===")

	jsonName := t.FieldByName("Name")
	if jsonTag := jsonName.Tag.Get("json"); jsonTag != "" {
		fmt.Printf("Name 字段的 json tag: %s\n", jsonTag)
	}
	dbTag := jsonName.Tag.Get("db")
	fmt.Printf("Name 字段的 db tag: %s\n", dbTag)
}
