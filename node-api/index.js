const express = require('express')
const app = express()
app.use(express.json({limit: '1mb'}))

function isDiagonal(mat){
  const rows = mat.length
  const cols = mat[0].length
  if(rows !== cols) return false
  for(let i=0;i<rows;i++){
    for(let j=0;j<cols;j++){
      if(i!==j && Math.abs(mat[i][j]) > 1e-9) return false
    }
  }
  return true
}

app.post('/stats', (req, res) => {
  // Accept either { matrices: [ [[...]] ] } or { matrix: [[...]] }
  const mats = req.body.matrices || (req.body.matrix ? [req.body.matrix] : [])
  if(!Array.isArray(mats) || mats.length===0){
    return res.status(400).json({error:'no matrices provided'})
  }
  let overallMax = -Infinity
  let overallMin = Infinity
  let sum = 0
  let count = 0
  let diagonal = []
  for(const mat of mats){
    for(const row of mat){
      for(const v of row){
        if(typeof v !== 'number') continue
        if(v>overallMax) overallMax = v
        if(v<overallMin) overallMin = v
        sum += v
        count++
      }
    }
    diagonal.push(isDiagonal(mat))
  }
  const avg = count? sum / count : null
  res.json({
    max: overallMax === -Infinity ? null : overallMax,
    min: overallMin === Infinity ? null : overallMin,
    sum,
    avg,
    diagonal
  })
})

const port = process.env.PORT || 3000
app.listen(port, ()=> console.log('Node API listening on', port))
