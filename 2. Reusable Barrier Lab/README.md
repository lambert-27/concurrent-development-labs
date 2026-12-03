# Concurrent Development - Year 4
## 2. Reusable Barrier Lab
*By Mark Lambert - C00192497*

---
## Licence
Licenced under the GNU General Public Licence V3.0 (GPLv3). See ```LICENCE``` in root directory of repo.
## Prerequisites
* **GoLang** installed on your system

## About
* ```reusable_barrier.go``` implements a reusable barrier for 10 goroutines by using an **atomic** integer in place of a mutex to lock
  the shared ```count``` variable when incrementing/decrementing, and an **unbuffered channel**
  for the signal, ensuring that all 10 *Part A* prints happen before any *Part B* prints,
  and all 10 *Part B* prints happen before goroutines exit.

## Dependencies
* This project uses ```golang.org/x/sync``` in ```reusable_barrier.go```

## How to Run
1. **Clone the repository:**
   ```bash
   git clone https://github.com/lambert-27/concurrent-development-labs.git
   ```

2. **Enter the 2. Reusable Barrier Lab directory:**
   ```bash
   cd "Concurrent-Dev/2. Reusable Barrier Lab"
   ```

3. **Run using**
   ```bash
   go run reusable_barrier.go
   ```
---

## Author
**Mark Lambert - C00192497**
* **Email:** [marklambert123@gmail.com](mailto:marklambert123@gmail.com)
* **College Email:** [c00192497@setu.ie](mailto:c00192497@setu.ie)


## GitHub Repository
[https://github.com/lambert-27/concurrent-development-labs/2. Reusable Barrier Lab](https://github.com/lambert-27/concurrent-development-labs/tree/main/2.%20Reusable%20Barrier%20Lab)