package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
)

func handleSubmitTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are accepted", http.StatusMethodNotAllowed)
		return
	}

	var data struct {
		A []int `json:"a"`
		B []int `json:"b"`
	}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Error decoding request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(data.A) == 0 || len(data.B) == 0 || len(data.A) != len(data.B) {
		http.Error(w, "Invalid input: 'a' and 'b' arrays must be non-empty and of equal length", http.StatusBadRequest)
		return
	}

	// Convert int slices to comma-separated strings
	aStr := make([]string, len(data.A))
	for i, v := range data.A {
		aStr[i] = strconv.Itoa(v)
	}
	bStr := make([]string, len(data.B))
	for i, v := range data.B {
		bStr[i] = strconv.Itoa(v)
	}

	cmd := exec.Command("../cuda-worker/cuda_worker", strings.Join(aStr, ","), strings.Join(bStr, ","))
	cmd.Dir = "../cuda-worker" // Set working directory for the command

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Error executing cuda_worker: %v\nOutput: %s", err, output)
		http.Error(w, "Error processing task: "+string(output), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "CUDA Worker Output: %s\n", string(output))
	log.Printf("Successfully processed task. CUDA Worker Output: %s", string(output))
}

func main() {
	fmt.Println("Go GPU Scheduler: Starting up...")

	http.HandleFunc("/submit_task", handleSubmitTask)

	port := ":8080"
	fmt.Printf("Scheduler listening on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
