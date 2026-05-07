// Определите структуру Person с полями Name (string) и Age (int). 
// Добавьте метод Greeting() string, который возвращает строку 
// вида "Hi, my name is <Name> and I am <Age> years old". 
// В main создайте экземпляр и выведите приветствие.

package main

import "fmt"

type Person struct{
	Age int
	Name string
}

func (person Person) HelloPerson() string{
	//text = "Hi, my name is %s and I am %d years old"
	return fmt.Sprintf("Hi, my name is %s and I am %d years old", person.Name, person.Age)
}


func main(){
	person := Person{Name: "Bob", Age: 25}
	fmt.Println(person.HelloPerson())
}