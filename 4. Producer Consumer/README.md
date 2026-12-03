# Concurrent Development - Year 4
## 4. Producer Consumer Problem
*By Mark Lambert - C00192497*

---
## Licence
Licenced under the GNU General Public Licence V3.0 (GPLv3). See ```LICENCE``` in root directory of repo.
## Prerequisites
* **GoLang** installed on your system

## About
* ```prodcon.go``` implements the *Producer Consumer Problem* using a buffered channel as the shared buffer.
* The buffer has a capacity of 20 events. 50 producers each create 10 events, and 50 consumers take events from the buffer and consume them. The program prints the id of each consumed event. The order of the output can change because the producers and consumers run concurrently.

## How to Run
1. **Clone the repository:**
   ```bash
   git clone https://github.com/lambert-27/concurrent-development-labs.git
   ```

2. **Enter the 4. Producer Consumer directory:**
   ```bash
   cd "concurrent-development-labs/4. Producer Consumer"
   ```

3. **Run using**
   ```bash
   go run prodcon.go
   ```
---

## Author
**Mark Lambert - C00192497**
* **Email:** [marklambert123@gmail.com](mailto:marklambert123@gmail.com)
* **College Email:** [c00192497@setu.ie](mailto:c00192497@setu.ie)


## GitHub Repository
[https://github.com/lambert-27/concurrent-development-labs/4. Producer Consumer](https://github.com/lambert-27/concurrent-development-labs/tree/main/4.%20Producer%20Consumer)