# Lem-in

Lem-in is a Go implementation of the classic **ant farm pathfinding problem**.  
It parses a map of rooms and tunnels, finds valid paths from start to end, and simulates ants moving through them.

## 🚀 Usage

```bash
# Build
go build -o lem-in

# Run with a map file
./lem-in tests/example.txt
```

The program will:
1. Validate the input map.
2. Print the original map.
3. Compute paths using maximum flow (Edmonds-Karp).
4. Simulate and print ant movements round by round.

## 📂 Project Structure
- `main.go` → entry point
- `parser/` → input parsing and validation
- `pathfinder/` → pathfinding algorithms
- `simulator/` → ant movement simulation
- `helpers/` → supporting data structures

## 👥 Authors
- Yousif Muhammad (**ymuhamma**)  
- Ahmed Alsafseef (**aalsafse**)  
