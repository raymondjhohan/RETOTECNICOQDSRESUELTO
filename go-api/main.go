package main

import (
    "encoding/json"
    "fmt"
    "io"
    "log"
    "math"
    "net/http"
    "os"

    "github.com/gofiber/fiber/v2"
)

type MatrixRequest struct {
    Matrix [][]float64 `json:"matrix"`
}

type QRResponse struct {
    Q [][]float64 `json:"Q"`
    R [][]float64 `json:"R"`
}

func main() {
    app := fiber.New()

    nodeURL := os.Getenv("NODE_API_URL")
    if nodeURL == "" {
        nodeURL = "http://node-api:3000/stats"
    }

    app.Post("/process", func(c *fiber.Ctx) error {
        var req MatrixRequest
        if err := c.BodyParser(&req); err != nil {
            return c.Status(400).JSON(fiber.Map{"error": "invalid request", "detail": err.Error()})
        }
        if len(req.Matrix) == 0 || len(req.Matrix[0]) == 0 {
            return c.Status(400).JSON(fiber.Map{"error": "matrix cannot be empty"})
        }

        Q, R, err := qrGS(req.Matrix)
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "qr failed", "detail": err.Error()})
        }

        rotated := rotate90Clockwise(req.Matrix)
        payload := map[string]any{"matrices": [][][]float64{rotated}}
        b, _ := json.Marshal(payload)
        resp, err := http.Post(nodeURL, "application/json", bytesReader(b))
        var nodeResp any
        if err != nil {
            nodeResp = map[string]string{"error": fmt.Sprintf("failed to call node api: %v", err)}
        } else {
            defer resp.Body.Close()
            data, _ := io.ReadAll(resp.Body)
            _ = json.Unmarshal(data, &nodeResp)
        }

        return c.JSON(fiber.Map{
            "qr":      QRResponse{Q: Q, R: R},
            "rotated": rotated,
            "node":    nodeResp,
        })
    })

    log.Fatal(app.Listen(":8080"))
}

func bytesReader(b []byte) io.Reader {
    return &reader{b: b, i: 0}
}

type reader struct {
    b []byte
    i int
}

func (r *reader) Read(p []byte) (int, error) {
    if r.i >= len(r.b) {
        return 0, io.EOF
    }
    n := copy(p, r.b[r.i:])
    r.i += n
    return n, nil
}

func rotate90Clockwise(m [][]float64) [][]float64 {
    rows := len(m)
    cols := len(m[0])
    out := make([][]float64, cols)
    for i := range out {
        out[i] = make([]float64, rows)
    }
    for r := 0; r < rows; r++ {
        for c := 0; c < cols; c++ {
            out[c][rows-1-r] = m[r][c]
        }
    }
    return out
}

func qrGS(a [][]float64) (Q [][]float64, R [][]float64, err error) {
    m := len(a)
    if m == 0 {
        return nil, nil, fmt.Errorf("empty matrix")
    }
    n := len(a[0])
    Q = make([][]float64, m)
    for i := 0; i < m; i++ {
        Q[i] = make([]float64, n)
    }
    R = make([][]float64, n)
    for i := 0; i < n; i++ {
        R[i] = make([]float64, n)
    }
    aCols := make([][]float64, n)
    for j := 0; j < n; j++ {
        aCols[j] = make([]float64, m)
        for i := 0; i < m; i++ {
            aCols[j][i] = a[i][j]
        }
    }
    qCols := make([][]float64, n)
    for k := 0; k < n; k++ {
        v := make([]float64, m)
        copy(v, aCols[k])
        for j := 0; j < k; j++ {
            rjk := dot(qCols[j], aCols[k])
            R[j][k] = rjk
            for i := 0; i < m; i++ {
                v[i] -= rjk * qCols[j][i]
            }
        }
        norm := normVec(v)
        if norm == 0 {
            R[k][k] = 0
            qCols[k] = make([]float64, m)
        } else {
            R[k][k] = norm
            qc := make([]float64, m)
            for i := 0; i < m; i++ {
                qc[i] = v[i] / norm
            }
            qCols[k] = qc
        }
    }
    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            Q[i][j] = qCols[j][i]
        }
    }
    return Q, R, nil
}

func dot(a, b []float64) float64 {
    s := 0.0
    for i := range a {
        s += a[i] * b[i]
    }
    return s
}

func normVec(a []float64) float64 {
    s := 0.0
    for _, v := range a {
        s += v * v
    }
    return math.Sqrt(s)
}
