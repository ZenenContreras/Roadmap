package main

import (
	"fmt"
	"encoding/json"
	"log"
)

// Aca vere json + net/http

//enconding/json tiene 4 herraminetas importantes

// json.Marshal	 -> Go → JSON
// json.Unmarshal -> JSON → Go
// json.NewEncoder -> Escribe JSON en un writer
// json.NewDecoder	-> Lee JSON desde un reader

type Posts []Post

type Post struct {
	ID int `json:"id"`
	Content string	`json:"content"`
}



func main () {

	//JSON MARSHALL

	fmt.Println("json marshal: ")

	post1 := Post{
		ID : 1, 
		Content : "Esto es un post en json",
	}

	// convierte un valor go a bytes json
	data, err := json.Marshal(post1)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(data)) //imprimir en string los bytes de json

	//JSON UNMARSHAL

	fmt.Println("json unmarshal: ")

	data2 := []byte(`{"ID": 1, "Content":"Esto es un post unmarshal"}`)

	var post2 Post

	err = json.Unmarshal(data2, &post2)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(post2)

	//ENCODER/DECODER

	// interfaces para interpretar a los writer y readers:

	// io.Writer - io.Reader

	// ENVIAR COMO RESPUESTA HTTP:

	// json.NewEncoder(w).Encode(post) -> crea un nuevo encoder que va a escribir en w y ahi convierte post a json y lo guarda

	// recibir peticiones HTTP

	//json.NewDecoder(r.body).Decode(&post) -> crea un decoder que puede leer el body de la peticion, luego interpreta el json y lo guarda en la direccion de post

	
}