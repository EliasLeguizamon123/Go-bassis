# Curso de Go - Resumen y Ejemplos

Este repositorio contiene ejemplos y explicaciones de los principales conceptos aprendidos en el curso de Go de Gentleman Programming. A continuación, se detallan los temas cubiertos, con ejemplos prácticos y referencias al código del proyecto.

---

## 1. Tipos de Datos

- **Primitivos:** `bool`, `string`, `int`, `int64`, `float64`, `byte`, `rune`, `complex64`, `complex128`.
- **Arrays y Slices:**  
  ```go
  arrayFijo := [3]int{1, 2, 3}
  sliceVariable := []int{4, 5, 6}
  sliceVariable = append(sliceVariable, 7)
  ```

  - **Mapas:**  
  ```go
  mapa := make(map[string]int)
  mapa["clave1"] = 1
  mapa["clave2"] = 2
  valor := mapa["clave1"]
  ```

## 2. Funciones 

- Básicas y con retorno múltiple:

```go
func suma(a int, b int) int {
  return a + b
}

func dividir(a int, b int) (int, error) {
  if b == 0 {
    return 0, errors.New("división por cero")
  }
  return a / b, nil
}
```

- Variádicas:

```go
func imprimirNombres(nombres ...string) {
  for _, nombre := range nombres {
    fmt.Println(nombre)
  }
}
```

- Closures:

```go
func contador() func() int {
  i := 0
  return func() int {
    i++
    return i
  }
}
```

## 3. Estructuras y metodos

- Structs
- Metodos asociados

## 4. Punteros

- * sirve para almacenar la dirección de memoria de una variable.
- & se utiliza para obtener la dirección de memoria de una variable.

## 5. interfaces

- Se utilizan para definir comportamientos.
- Permiten la implementación de métodos en diferentes tipos.

```go
type Animal interface {
  HacerSonido() string
}

type Perro struct{}

func (p Perro) HacerSonido() string {
  return "Guau"
}

type Gato struct{}

func (g Gato) HacerSonido() string {
  return "Miau"
}
```

## 6. Control de flujo
- Condicionales: `if`, `switch`.
- Bucles: `for`, `range`.

## 7. Manejo de error

- Uso del tipo error y manejo de errores en funciones como dividir

## 8. Go Routines y Concurrencia

- Las goroutines son funciones que se ejecutan de manera concurrente con otras funciones.
- Se utilizan para realizar tareas en paralelo y mejorar el rendimiento de las aplicaciones.
- Mutex: se utiliza para sincronizar el acceso a recursos compartidos entre goroutines.

## 9. Packages y domains

- Organizacion del codigo en paquetes y dominios

```bash
go-learn/
│
├── [go.mod](http://_vscodecontentref_/0)
├── [init.go](http://_vscodecontentref_/1)                // Punto de entrada principal
├── domain/
│   ├── [app.go](http://_vscodecontentref_/2)             // Lógica de aplicación
│   └── entities/
│       ├── [Persona.go](http://_vscodecontentref_/3)     // Definición de Persona
│       └── [Elemento.go](http://_vscodecontentref_/4)    // Definición de TipoElemento
└── [README.md](http://_vscodecontentref_/5)
```

