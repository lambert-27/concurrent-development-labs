# Concurrent Development - Year 4
## Conway's Game of Life
*By Mark Lambert - C00192497*

---
## Licence
Licenced under the GNU General Public Licence V3.0 (GPLv3). See ```LICENCE``` in root directory of repo.
## Prerequisites
* **GoLang** installed on your system
* **Raylib** Go bindings are included as a dependency in the root ```go.mod``` file

## About
* ```gameoflife.go``` implements Conway's *Game of Life* using a 300 by 300 grid.
* The grid is randomly initialised, and the cells are updated using double buffering so each generation is calculated from the previous generation. The simulation is displayed in a window and updates every 20 frames.

## How to Run
1. **Clone the repository:**
   ```bash
   git clone https://github.com/lambert-27/Concurrent-Dev.git
   ```

2. **Enter the Conways Game of Life directory:**
   ```bash
   cd "Concurrent-Dev/Conways Game of Life"
   ```

3. **Run using**
   ```bash
   go run gameoflife.go
   ```
---

## Author
**Mark Lambert - C00192497**
* **Email:** [marklambert123@gmail.com](mailto:marklambert123@gmail.com)
* **College Email:** [c00192497@setu.ie](mailto:c00192497@setu.ie)
