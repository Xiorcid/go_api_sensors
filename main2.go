package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type test_json struct {
	Value string `json:"value"`
}

func getHandler(rw http.ResponseWriter, req *http.Request) {
	// Handle GET request
	if req.Method == http.MethodGet {
		fmt.Fprintln(rw, "Hello from Go server!")
		fmt.Println("GET request received!")
		return
	}

	http.Error(rw, "Method not allowed", http.StatusMethodNotAllowed)
}

func postHandler(rw http.ResponseWriter, req *http.Request) {
	// Handle POST request
	if req.Method == http.MethodPost {
		fmt.Fprintln(rw, "POST request received!")
		fmt.Println("POST request received!")

		var data map[string]interface{}

		err := json.NewDecoder(req.Body).Decode(&data)
		if err != nil {
			http.Error(rw, "Invalid JSON", http.StatusBadRequest)
			return
		}
		defer req.Body.Close()

		// body, err := io.ReadAll(req.Body)
		// if err != nil {
		// 	http.Error(rw, "Invalid request body", http.StatusBadRequest)
		// 	return
		// }

		// fmt.Println(string(body))

		fmt.Println(data)

		return
	}

	http.Error(rw, "Method not allowed", http.StatusMethodNotAllowed)
}

func testHandler(rw http.ResponseWriter, req *http.Request) {
	params := req.URL.Query()

	for key, values := range params {
		fmt.Println(key, values)
	}
}

func main() {
	// GET request
	resp, err := http.Get("https://api.chucknorris.io/jokes/random")
	if err != nil {
		fmt.Println(err)
	}
	var norris test_json
	json.NewDecoder(resp.Body).Decode(&norris)
	fmt.Println(norris.Value)
	defer resp.Body.Close()

	// POST request
	var payload test_json
	payload.Value = "Norris"
	var body bytes.Buffer
	json.NewEncoder(&body).Encode(&payload)
	resp, err = http.Post("https://httpbin.org/post", "application/json", &body)
	if err != nil {
		fmt.Println(err)
	}
	json.NewDecoder(resp.Body).Decode(&payload)
	fmt.Println(payload.Value)
	defer resp.Body.Close()

	// Handle GET
	http.HandleFunc("/get", getHandler)

	// Handle POST
	http.HandleFunc("/post", postHandler)

	// Handle test
	http.HandleFunc("/test", testHandler)

	fmt.Print(http.ListenAndServe(":5000", nil))
}
