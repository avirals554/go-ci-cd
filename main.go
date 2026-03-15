package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error in loading the file in the code ")
	}
	path := os.Getenv("REPO_PATH")

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("someone tried to connect to us!!")
		w.Write([]byte("200 ,ok" + r.Header.Get("X-GitHub-Event")))
		cmd := exec.Command("git", "pull", "origin", "main")
		cmd.Dir = path
		out, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Println("error:", err)
			fmt.Println("output:", string(out))
			return
		}
		fmt.Println(string(out))
		cmd = exec.Command("go", "build", "./...")
		cmd.Dir = path
		out, err = cmd.CombinedOutput()
		if err != nil {
			fmt.Println("error:", err)
			fmt.Println("output:", string(out))
			return
		}
		fmt.Println(string(out))
		cmd = exec.Command("go", "test", "./...")
		cmd.Dir = path
		out, err = cmd.CombinedOutput()
		if err != nil {
			fmt.Println("error:", err)
			fmt.Println("output:", string(out))
			return
		}
		fmt.Println(string(out))
	})

	http.ListenAndServe(":8080", nil)

}
