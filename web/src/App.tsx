import { useEffect, useMemo, useState } from 'react'

type Draw = {
  date: string
  weekday: string
  numbers: number[]
  superzahl: number
}

type TopNumber = {
  number: number
  count: number
}

type DrawsResponse = {
  year: number
  draws: Draw[]
  stats: {
    counts: Record<number, number>
    top: TopNumber[]
    superzahlCounts?: Record<number, number>
  }
}

const TOP_CHOICES = [5, 10, 15]

function App() {
  const [years, setYears] = useState<number[]>([])
  const [year, setYear] = useState<number>()
  const [top, setTop] = useState<number>(10)
  const [data, setData] = useState<DrawsResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    loadYears()
  }, [])

  useEffect(() => {
    if (year) {
      loadDraws(false)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [year, top])

  const loadYears = async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await fetch('/api/years')
      if (!res.ok) throw new Error('Konnte Jahre nicht laden')
      const payload: number[] = await res.json()
      setYears(payload)
      setYear(payload[0])
    } catch (err: any) {
      setError(err.message || 'Unbekannter Fehler beim Laden der Jahre')
    } finally {
      setLoading(false)
    }
  }

  const loadDraws = async (force: boolean) => {
    if (!year) return
    setLoading(true)
    setError(null)
    try {
      const res = await fetch(`/api/draws?year=${year}&top=${top}${force ? '&force=true' : ''}`)
      if (!res.ok) throw new Error('Konnte Ziehungen nicht laden')
      const payload: DrawsResponse = await res.json()
      setData(payload)
    } catch (err: any) {
      setError(err.message || 'Unbekannter Fehler beim Laden der Ziehungen')
    } finally {
      setLoading(false)
    }
  }

  const topNumbers = useMemo(() => data?.stats.top ?? [], [data])

  return (
    <div>
      <header>
        <h1>Lotto 6aus49 Archiv</h1>
      </header>
      <div className="container">
        <div className="controls">
          <select
            className="select"
            value={year ?? ''}
            onChange={(e) => setYear(Number(e.target.value))}
            disabled={loading}
          >
            <option value="" disabled>
              Jahr wählen
            </option>
            {years.map((y) => (
              <option key={y} value={y}>
                {y}
              </option>
            ))}
          </select>
          <select className="select" value={top} onChange={(e) => setTop(Number(e.target.value))}>
            {TOP_CHOICES.map((choice) => (
              <option key={choice} value={choice}>
                Top {choice}
              </option>
            ))}
          </select>
          <button className="button" onClick={() => loadDraws(true)} disabled={!year || loading}>
            Refresh (Cache bypass)
          </button>
        </div>

        {loading && <div className="status">Lade Daten...</div>}
        {error && <div className="error">{error}</div>}

        {data && (
          <>
            <div className="card">
              <h2>Häufigste Zahlen (Top {top})</h2>
              <div className="top-list">
                {topNumbers.map((item) => (
                  <span className="chip" key={item.number}>
                    {item.number} ({item.count})
                  </span>
                ))}
              </div>
            </div>

            <div className="card">
              <h2>Ziehungen {data.year}</h2>
              {data.draws.map((draw) => (
                <div className="draw-row" key={`${draw.date}-${draw.superzahl}`}>
                  <div>{draw.date}</div>
                  <div>{draw.weekday}</div>
                  <div className="numbers">
                    {draw.numbers.map((n) => (
                      <span className="chip" key={n}>
                        {n}
                      </span>
                    ))}
                  </div>
                  <div>
                    <span className="chip superzahl">SZ {draw.superzahl}</span>
                  </div>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  )
}

export default App
