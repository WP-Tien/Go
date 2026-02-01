package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	mw "restapi/internal/api/middlewares"
	"strings"
	"time"
)

type user struct {
	Name string `json:"name"`
	Age  string `json:"age"`
	City string `json:"city"`
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprint(w, "Hello Root Route")
	w.Write([]byte("Hello Root Route"))
	fmt.Println("Hello Root Route")
}

func teacherHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello Teacher Route"))
	fmt.Println("Hello Teachers Route")
	fmt.Println(r.Method)
	switch r.Method {
	// teachers/{id}
	// teachers/?key=value&query=value2&sortby=email&sortorder=ASC
	case http.MethodGet:
		fmt.Println(r.URL.Path)
		path := strings.TrimPrefix(r.URL.Path, "/teachers/")
		userID := strings.TrimSuffix(path, "/")

		fmt.Println("The ID is:", userID)

		fmt.Println("Query Parmas", r.URL.Query())
		queryParams := r.URL.Query()
		sortby := queryParams.Get("sortby")
		key := queryParams.Get("key")
		sortorder := queryParams.Get("sortorder")

		if sortorder == "" {
			sortorder = "DESC"
		}

		fmt.Printf("Sortby: %v, Sort order: %v, Key: %v", sortby, sortorder, key)

	case http.MethodPost:
		// Parse form data (necessary for x-www-form-urlencoded)
		// err := r.ParseForm()
		// if err != nil {
		// 	http.Error(w, "Error parsing form", http.StatusBadRequest)
		// 	return
		// }

		// fmt.Println("Form:", r.Form)

		// // Prepare response data
		// response := make(map[string]interface{})
		// for key, value := range r.Form {
		// 	response[key] = value[0]
		// }

		// fmt.Println("Processed Response Map:", response)

		// // RAW body
		// body, err := io.ReadAll(r.Body)
		// if err != nil {
		// 	return
		// }
		// defer r.Body.Close()

		// fmt.Println("RAW body:", body)
		// fmt.Println("RAW body:", string(body))

		// // If you expect json data
		// var userInstance user
		// err = json.Unmarshal(body, &userInstance)
		// if err != nil {
		// 	return
		// }

		// fmt.Println("Unmarshaled JSON intro an instance of user struct", userInstance)
		// fmt.Println("Received user name as:", userInstance.Name)

		// // Prepare response data
		// response1 := make(map[string]interface{})
		// for key, value := range r.Form {
		// 	response[key] = value[0]
		// }

		// err = json.Unmarshal(body, &response1)
		// if err != nil {
		// 	return
		// }

		// fmt.Println("Unmarshaled JSON into a map", response1)

		// // Acess the request details
		// fmt.Println("Body:", r.Body)
		// fmt.Println("Form:", r.Form)
		// fmt.Println("Header", r.Header)
		// fmt.Println("Context:", r.Context())
		// fmt.Println("ContextLength:", r.ContentLength)
		// fmt.Println("Host:", r.Host)
		// fmt.Println("Method", r.Method)
		// fmt.Println("Protocol:", r.Proto)
		// fmt.Println("Remote Addr:", r.RemoteAddr)
		// fmt.Println("Request URI:", r.RequestURI)
		// fmt.Println("TLS", r.TLS)
		// fmt.Println("Trailer", r.Trailer)
		// fmt.Println("Transfer Encoding", r.TransferEncoding)
		// fmt.Println("URL:", r.URL)
		// fmt.Println("User Agent:", r.UserAgent())
		// fmt.Println("Port:", r.URL.Port())
		// fmt.Println("URL Scheme:", r.URL.Scheme)

		w.Write([]byte("Hello POST Method on Teachers Route"))
		fmt.Println("Hello POST Method on Teachers Route")
	case http.MethodPut:
		w.Write([]byte("Hello PUT Method on Teachers Route"))
		fmt.Println("Hello PUT Method on Teachers Route")
	case http.MethodPatch:
		w.Write([]byte("Hello PATCH Method on Teachers Route"))
		fmt.Println("Hello PATCH Method on Teachers Route")
	case http.MethodDelete:
		w.Write([]byte("Hello DELETE Method on Teachers Route"))
		fmt.Println("Hello DELETE Method on Teachers Route")
	}
}

func studentHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello Students Route"))
	fmt.Println("Hello Students Route")
	fmt.Println(r.Method)
	switch r.Method {
	case http.MethodGet:
		w.Write([]byte("Hello GET Method on Students Route"))
		fmt.Println("Hello GET Method on Students Route")
	case http.MethodPost:
		w.Write([]byte("Hello POST Method on Students Route"))
		fmt.Println("Hello POST Method on Students Route")
	case http.MethodPut:
		w.Write([]byte("Hello PUT Method on Students Route"))
		fmt.Println("Hello PUT Method on Students Route")
	case http.MethodPatch:
		w.Write([]byte("Hello PATCH Method on Students Route"))
		fmt.Println("Hello PATCH Method on Students Route")
	case http.MethodDelete:
		w.Write([]byte("Hello DELETE Method on Students Route"))
		fmt.Println("Hello DELETE Method on Students Route")
	}
}

func execsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello Students Route"))
	fmt.Println("Hello Execs Route")
	fmt.Println(r.Method)
	switch r.Method {
	case http.MethodGet:
		w.Write([]byte("Hello GET Method on Execs Route"))
		fmt.Println("Hello GET Method on Execs Route")
	case http.MethodPost:
		fmt.Println("Query:", r.URL.Query())
		fmt.Println("name:", r.URL.Query().Get("name"))
		fmt.Println("name:", r.URL.Query().Get("name"))

		// Parse form data (necessary for x-www-form-urlencoded)
		err := r.ParseForm()
		if err != nil {
			return
		}

		fmt.Println("Hello POST Method on Execs Route", r.Form)
		w.Write([]byte("Hello POST Method on Execs Route"))
	case http.MethodPut:
		w.Write([]byte("Hello PUT Method on Execs Route"))
		fmt.Println("Hello PUT Method on Execs Route")
	case http.MethodPatch:
		w.Write([]byte("Hello PATCH Method on Execs Route"))
		fmt.Println("Hello PATCH Method on Execs Route")
	case http.MethodDelete:
		w.Write([]byte("Hello DELETE Method on Execs Route"))
		fmt.Println("Hello DELETE Method on Execs Route")
	}
}

func main() {
	port := ":3000"

	cert := "server.crt"
	key := "server.key"

	mux := http.NewServeMux()

	mux.HandleFunc("/", rootHandler)

	mux.HandleFunc("/teachers/", teacherHandler)

	mux.HandleFunc("/students/", studentHandler)

	mux.HandleFunc("/execs/", execsHandler)

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	rl := mw.NewRateLimiter(5, time.Minute)

	hppOptions := mw.HPPOptions{
		CheckQuery:                  true,
		CheckBody:                   true,
		CheckBodyOnlyForContentType: "application/x-www-form-urlencoded",
		Whitelist:                   []string{"sortBy", "sortOrder", "name", "age", "class"},
	}

	// Create custom server
	server := &http.Server{
		Addr:    port,
		Handler: mw.Hpp(hppOptions)(rl.Middleware(mw.Compression(mw.ResponseTimeMiddleware(mw.SecurityHeaders(mux))))),
		// Handler: middlewares.Cors(mux),
		// Handler:   mux,
		TLSConfig: tlsConfig,
	}

	fmt.Println("Server is running on port: ", port)
	err := server.ListenAndServeTLS(cert, key)
	if err != nil {
		log.Fatalln("Error starting the server", err)
	}
}
