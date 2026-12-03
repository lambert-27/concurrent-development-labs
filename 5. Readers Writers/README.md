# Concurrent Development - Year 4
## 5. Readers Writers Problem
*By Mark Lambert - C00192497*

---
## Licence
Licenced under the GNU General Public Licence V3.0 (GPLv3). See ```LICENCE``` in root directory of repo.
## Prerequisites
* **GoLang** installed on your system

## About
* ```readerswriters.go``` implements the *Readers Writers Problem* using a shared integer value, a reader count and a turnstile barrier
* 10 readers and 10 writers run forever. Readers can read the shared value at the same time, while writers wait until there aren't any active readers before updating it
* The turnstile helps prevent writer starvation by blocking new readers when a writer is waiting. The first reader locks the shared value for writers, and the last reader unlocks it when all readers finish
* The program prints the value each reader reads and the value each writer writes

## How to Run
1. **Clone the repository:**
   ```bash
   git clone https://github.com/lambert-27/concurrent-development-labs.git
   ```

2. **Enter the 5. Readers Writers directory:**
   ```bash
   cd "concurrent-development-labs/5. Readers Writers"
   ```

3. **Run using**
   ```bash
   go run readerswriters.go
   ```
---

## Author
**Mark Lambert - C00192497**
* **Email:** [marklambert123@gmail.com](mailto:marklambert123@gmail.com)
* **College Email:** [c00192497@setu.ie](mailto:c00192497@setu.ie)


## GitHub Repository
[https://github.com/lambert-27/concurrent-development-labs/5. Readers Writers](https://github.com/lambert-27/concurrent-development-labs/tree/main/5.%20Readers%20Writers)