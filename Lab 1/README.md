# Concurrent Development - Year 4
## Lab 1
*By Mark Lambert - C00192497*

---
## Licence
Licenced under the GNU General Public Licence V3.0 (GPLv3). See ```LICENCE``` in root directory of repo.
## Prerequisites
* **GoLang** installed on your system

## About
* ```barrier.go``` implements a barrier for 10 goroutines by using a **mutex** to lock 
the shared ```count ``` variable when incrementing. A **channel** is used as a binary semaphore
ensuring that all 10 *Part A* print lines happen before any *Part B* prints
* ```rendezvous.go``` implements a rendezvous on 5 threads. Each goroutine executes
*Part A* then sends a signal on a shared channel, waits for the release signal,
and prints *Part B*. All 5 signals are collected in  ```main``` before being released, ensuring
that all *Part A* prints happen before any *Part B*.

## Dependencies
* This project uses ```golang.org/x/sync``` in ```barrier.go```

## How to Run
1. **Clone the repository:**
   ```bash
   git clone https://github.com/lambert-27/Concurrent-Dev.git
   ```

2. **Enter the Lab 1 directory:**
   ```bash
   cd "Concurrent-Dev/Lab 1"
   ```

3. **Run all of the files in the directory using:**
   ```bash
   go run . 
   ```
   **Or run each file individually using**
   ```bash
   go run file_name.go
   ``` 
---

## Author
**Mark Lambert - C00192497**
* **Email:** [marklambert123@gmail.com](mailto:marklambert123@gmail.com)
* **College Email:** [c00192497@setu.ie](mailto:c00192497@setu.ie)
