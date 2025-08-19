package main

import (
	"errors"
	"fmt"
	"go-learn/domain"
	"math"
	"time"
)

// func basica

func suma(a int, b int) int {
	return a + b
}

// func return + 1 valor

func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("no se dividir x 0")
	}

	cociente := a / b

	return cociente, nil
}

// func con nro variable de arg

func imprimirNombres(nombres ...string) {
	for _, nombre := range nombres {
		fmt.Println(nombre)
	}
}

// closure

func contador() func() int {
	c := 0

	return func() int {
		c++
		return c
	}
}

// Clases no existen entonces se asigan func a structs
type Rectangulo struct {
	Ancho, Alto float64
}

func (r Rectangulo) Area() float64 {
	return r.Alto * r.Ancho
}

// Punteros

// * -> Puntero
// & -> Direccion de memoria

// func incrementar(num int) {
// 	num++
// }

func incrementar(num *int) {
	*num++
}

// por que usar punteros ? queremos usar el elemento original (mala practica)

// las interfaces no se implementan, se cumplen

type Forma interface {
	Area() float64
}

type Circulo struct {
	Radio float64
}

func (c Circulo) Area() float64 {
	return math.Pi * c.Radio * c.Radio
}

func ImprimirArea(f Forma) {
	fmt.Printf("Area: %.2f\n", f.Area())
}

var cualquiera interface{} // Any en TS

// Go routine => Hilo de ejecucion ligero virtual
// Channel => Comunica cosas entre Goriutibnes

// chan<- el canal recibe cosas | <- chan el canal envia cosas

func hablar(canal chan<- string) {
	time.Sleep(1 * time.Second)
	canal <- "Hola desde la Rutina"
}

func imprimirMensaje(canal <-chan string) {
	fmt.Println("Esperando el mensaje")
	msg := <-canal

	fmt.Println(msg)
}

func main() {

	domain.App()

	// canal2 := make(chan int)

	// go func() {
	// 	for i := 0; i < 5; i++ {
	// 		canal2 <- i
	// 	}

	// 	close(canal2)
	// }()

	// for num := range canal2 {
	// 	fmt.Println("Numero recibido: ", num)
	// }

	// // ejemplo Mutex

	// var contador int
	// var mu sync.RWMutex

	// // writer

	// go func() {
	// 	for i := 0; i < 5; i++ {
	// 		mu.Lock()
	// 		contador++
	// 		mu.Unlock()
	// 		time.Sleep(100 * time.Millisecond)
	// 	}
	// }()

	// // reader

	// for i := 0; i < 5; i++ {
	// 	go func(id int) {
	// 		for j := 0; j < 5; j++ {
	// 			mu.RLock()
	// 			fmt.Printf("Leyendo desde la GoRoutine %d: %d\n", id, contador)
	// 			mu.RUnlock()
	// 			time.Sleep(100 * time.Millisecond)
	// 		}
	// 	}(i)
	// }

	// time.Sleep(2 * time.Second)

	// canal := make(chan string)

	// go hablar(canal)

	// imprimirMensaje(canal)

	// c := Circulo{Radio: 5}

	// ImprimirArea(c)
	// valor := 10
	// // no sirve hay que poner un puntero
	// fmt.Println(valor)
	// incrementar(&valor)
	// fmt.Println(valor)

	// puntero := new(int)

	// fmt.Println(*puntero)

	// *puntero = 20

	// fmt.Println(*puntero)
	// cociente, error := dividir(10, 3)

	// if error != nil {
	// 	fmt.Println(error)
	// 	return
	// }

	// fmt.Println(cociente)

	// cont := contador()

	// fmt.Println("contador: ", cont())
	// fmt.Println("contador: ", cont())
	// fmt.Println("contador: ", cont())
	// fmt.Println("contador: ", cont())
	// fmt.Println("contador: ", cont())
	// fmt.Println("contador: ", cont())
	// fmt.Println("contador: ", cont())

	defer fmt.Println("FIN")
	// fmt.Println("Hola mundo")

	// entero := 10
	// decimal := 3.14

	// suma := entero + int(decimal)

	// fmt.Println(suma)

	// // Text

	// mensaje := "Hola, "
	// concatenado := mensaje + "Mundo"

	// enMays := strings.ToUpper(concatenado)

	// fmt.Println(enMays)

	// // Bool

	// // esTrue = true

	// // Arrays Y slices

	// arrayFijo := [3]int{1, 2, 3}

	// sliceVariable := []int{4, 5, 6}
	// sliceVariable = append(sliceVariable, 7)

	// fmt.Println(arrayFijo, sliceVariable)

	// // dicts

	// diccionario := map[string]int{
	// 	"key1": 1,
	// 	"key2": 2,
	// }

	// fmt.Println(diccionario)

	// // struct

	// type Persona struct {
	// 	Nombre string
	// 	Edad   int
	// }

	// persona := Persona{Nombre: "Elias", Edad: 28}

	// fmt.Println(persona)

	// Condicionales

	// edad := 20

	// if edad < 18 {
	// 	fmt.Println("sos menor de edad")
	// 	return
	// }

	// fmt.Println("sos mayor de edad")

	// // Bucle clasico

	// for i := 0; i < 5; i++ {
	// 	fmt.Printf("Iteracion: %d\n", i)
	// }

	// // While
	// n := 0

	// for n < 3 {
	// 	fmt.Printf("Iteracion: %d\n", n)
	// 	n++
	// }

	// // Bucle infinito

	// for {
	// 	n++
	// 	if n == 5 {
	// 		continue
	// 	}

	// 	fmt.Printf("Iteracion infinita: %d\n", n)

	// 	if n > 7 {
	// 		break
	// 	}
	// }

	// // Range
	// slice := []string{"uno", "dos", "tres"}

	// for index, value := range slice {
	// 	fmt.Printf("Indice: %d, Valor: %s\n", index, value)
	// }

	// // Switch

	// valor := 3

	// switch valor {
	// case 1:
	// 	fmt.Println("Valor es 1")
	// case 2:
	// 	fmt.Println("Valor es 2")
	// default:
	// 	fmt.Println("No es ni 1 ni 2")
	// }
}

// tipos de datos

// bool, string | condicionales y representar texto
// int, int64, int32, ... | enteros, se puede controlar el size de los enteros
// uin, uin64, uin32, ... | entero sin signo, solo positivos
// float, float64, float32 | representar valores numericos reales y con punto
// byte === uint8 | trabaja con datos binarios
// rune === int32 | cuando queremos representar un solo caracter que ocupa mas de un btye (emoji)
// complex64, complex128 | tiene una parte real y una imaginaria | N + iN
