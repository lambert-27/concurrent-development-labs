# Concurrent Development - Year 4
## 1. Barrier Lab
*By Mark Lambert - C00192497*

---
## Licence
Licenced under the GNU General Public Licence V3.0 (GPLv3). See ```LICENCE``` in root directory of repo.
## Prerequisites
* **GoLang** installed on your system

## About
* ```barrier.go``` implements a barrier for 10 goroutines by using a **mutex** to lock
  the shared ```count``` variable when incrementing/decrementing, and an **unbuffered channel**
  for the signal, ensuring that all 10 *Part A* prints happen before any *Part B* prints,
  and all 10 *Part B* prints happen before goroutines exit.
* ```rendezvous.go``` implements a rendezvous. Each goroutine executes
  *Part A*, then exchanges signals directly with the other goroutine using two buffered
  channels (one goroutine sends on ```aArrived``` and waits on ```bArrived```, the other does
  the reverse), ensuring both *Part A* prints happen before either *Part B* print.

## Dependencies
* This project uses ```golang.org/x/sync``` in ```barrier.go```

## How to Run
1. **Clone the repository:**
   ```bash
   git clone https://github.com/lambert-27/concurrent-development-labs.git
   ```

2. **Enter the 1. Barrier Lab directory:**
   ```bash
   cd "Concurrent-Dev/1. Barrier Lab"
   ```

3. **Run each file individually using**
   ```bash
   go run file_name.go
   ```
   where ```file_name.go``` is ```rendezvous.go``` or ```barrier.go```
---

## Author
**Mark Lambert - C00192497**
* **Email:** [marklambert123@gmail.com](mailto:marklambert123@gmail.com)
* **College Email:** [c00192497@setu.ie](mailto:c00192497@setu.ie)


## GitHub Repository
[https://github.com/lambert-27/concurrent-development-labs/1. Barrier Lab](https://github.com/lambert-27/concurrent-development-labs/tree/main/1.%20Barrier%20Lab)