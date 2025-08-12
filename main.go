package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

func uploadChunk(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("X-Upload-Id")
	idx := r.Header.Get("X-Chunk-Index")
	if id == "" || idx == "" { http.Error(w, "headers",400); return }
	i, _ := strconv.Atoi(idx)

	dir := filepath.Join("uploads", id)
	os.MkdirAll(dir, 0755)
	f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%06d.part", i)))
	if err != nil { http.Error(w, err.Error(), 500); return }
	defer f.Close()
	io.Copy(f, r.Body)
	fmt.Fprintln(w, "ok")
}

func assemble(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	totalStr := r.URL.Query().Get("total")
	total, _ := strconv.Atoi(totalStr)
	out, _ := os.Create(filepath.Join("uploads", id+".bin"))
	defer out.Close()
	for i:=0;i<total;i++ {
		part := filepath.Join("uploads", id, fmt.Sprintf("%06d.part", i))
		pf, err := os.Open(part)
		if err != nil { http.Error(w, "chunk faltando", 400); return }
		io.Copy(out, pf); pf.Close()
	}
	fmt.Fprintln(w, "assembled", out.Name())
}

func main() {
	os.MkdirAll("uploads", 0755)
	http.HandleFunc("/upload", uploadChunk)
	http.HandleFunc("/assemble", assemble)
	log.Println("Chunked Upload em :8089 -> POST /upload (X-Upload-Id, X-Chunk-Index), GET /assemble?id=ID&total=N")
	log.Fatal(http.ListenAndServe(":8089", nil))
}
