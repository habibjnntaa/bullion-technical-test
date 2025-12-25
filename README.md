## Struktur Folder
```text
technical-test/
├── data/               # Letakkan file CSV input di sini atau buat directory sendiri untuk datanya diambil
├── logic/              # folder untuk meletakkan logical dari program
├── results/            # hasil dari jalannya program berupa .csv
├── tools/              # untuk membantuk seperti validation function, variable, dll.
├── main.go             # filtering dan menjalankan proses.
├── main_test.go        # Unit testing.
├── go.mod              # Modul Go.
```


## Run Unit Test
```bash
go test -v
```


## Run Program
```bash
go run . -d {name_directory} -s {datetime RFC-3339} -e  {datetime RFC-3339}
```
or : 
```bash
go run main.go -d {name_directory} -s {datetime RFC-3339} -e  {datetime RFC-3339}
```

Example : 
```bash
go run . -d ./data -s 2025-12-01T00:00:00+07:00 -e 2025-12-26T00:00:00+07:00
```
or : 
```bash
go run main.go -d ./data -s 2025-12-01T00:00:00+07:00 -e 2025-12-26T00:00:00+07:00
```