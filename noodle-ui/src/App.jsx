import React, { useState, useEffect, useCallback, useRef } from 'react'
import DryingRoom3D from './components/DryingRoom3D.jsx'
import MonitorPanel from './components/MonitorPanel.jsx'

const API_BASE = '/api'

async function fetchJSON(url) {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  return res.json()
}

export default function App() {
  const [readings, setReadings] = useState([])
  const [selectedSensor, setSelectedSensor] = useState(null)
  const [status, setStatus] = useState('live')
  const [lastUpdate, setLastUpdate] = useState(null)
  const [progress, setProgress] = useState(null)
  const [countdown, setCountdown] = useState(null)
  const [calculating, setCalculating] = useState(false)
  const countdownRef = useRef(null)

  const refresh = useCallback(async () => {
    try {
      const data = await fetchJSON(`${API_BASE}/readings/latest`)
      if (data.ok && Array.isArray(data.data)) {
        const sorted = [...data.data].sort((a, b) => {
          if (a.grid_x !== b.grid_x) return a.grid_x - b.grid_x
          if (a.grid_y !== b.grid_y) return a.grid_y - b.grid_y
          return a.grid_z - b.grid_z
        })
        setReadings(sorted)
        setStatus('live')
        setLastUpdate(new Date())
      } else {
        setStatus('offline')
      }
    } catch {
      setStatus('offline')
    }
  }, [])

  const calculateProgress = useCallback(async () => {
    setCalculating(true)
    try {
      const data = await fetchJSON(`${API_BASE}/drying-progress`)
      if (data.ok && data.data) {
        setProgress(data.data)
        setCountdown(data.data.remaining_minutes)
      }
    } catch {
      // ignore
    } finally {
      setCalculating(false)
    }
  }, [])

  useEffect(() => {
    refresh()
    const id = setInterval(refresh, 5000)
    return () => clearInterval(id)
  }, [refresh])

  useEffect(() => {
    if (countdown == null || countdown <= 0) {
      if (countdownRef.current) {
        clearInterval(countdownRef.current)
        countdownRef.current = null
      }
      return
    }
    if (countdownRef.current) {
      clearInterval(countdownRef.current)
    }
    countdownRef.current = setInterval(() => {
      setCountdown((prev) => {
        if (prev == null || prev <= 0) return 0
        return prev - 1
      })
    }, 60_000)
    return () => {
      if (countdownRef.current) {
        clearInterval(countdownRef.current)
        countdownRef.current = null
      }
    }
  }, [countdown])

  const formatCountdown = (mins) => {
    if (mins == null || mins < 0) return '--:--'
    const h = Math.floor(mins / 60)
    const m = mins % 60
    if (h > 0) {
      return `${h}小时${m}分`
    }
    return `${m}分`
  }

  const getCountdownClass = () => {
    if (countdown == null || countdown <= 0) return 'countdown-done'
    if (countdown <= 15) return 'countdown-warn'
    if (countdown <= 30) return 'countdown-soon'
    return ''
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>挂面烘干房 · 温湿度监控</h1>
        <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
          <button className="refresh-btn" onClick={refresh}>刷新</button>
          <span className={`status-badge ${status}`}>
            <span className="status-dot" />
            {status === 'live' ? '实时' : '离线'}
          </span>
        </div>
      </header>

      <div className="main-grid">
        <div className="chart-card">
          <h2>烘干房三维温湿度分布</h2>
          <DryingRoom3D
            readings={readings}
            selectedSensor={selectedSensor}
            onSelect={setSelectedSensor}
          />
        </div>

        <MonitorPanel
          readings={readings}
          selectedSensor={selectedSensor}
          onSelect={setSelectedSensor}
          lastUpdate={lastUpdate}
        />
      </div>

      <div className="drying-progress">
        <button
          className={`progress-btn ${calculating ? 'loading' : ''}`}
          onClick={calculateProgress}
          disabled={calculating}
        >
          {calculating ? '测算中…' : '一键测算烘干进度'}
        </button>

        {progress && (
          <div className="progress-display">
            <div className="countdown-label">预计还需烘干</div>
            <div className={`countdown-display ${getCountdownClass()}`}>
              {progress.remaining_minutes === 0 ? '已干透！' : formatCountdown(countdown)}
            </div>
            <div className="progress-stats">
              <div className="stat">
                <span className="stat-label">当前湿度</span>
                <span className="stat-value">{progress.current_humidity?.toFixed(1)}%</span>
              </div>
              <div className="stat">
                <span className="stat-label">目标湿度</span>
                <span className="stat-value">{progress.target_humidity?.toFixed(1)}%</span>
              </div>
              <div className="stat">
                <span className="stat-label">下降速度</span>
                <span className="stat-value">{progress.decline_rate_pct_per_hour?.toFixed(2)}%/小时</span>
              </div>
              <div className="stat">
                <span className="stat-label">参与传感器</span>
                <span className="stat-value">{progress.sensor_count}</span>
              </div>
            </div>
            <div className="progress-eta">{progress.eta_msg}</div>
          </div>
        )}
      </div>
    </div>
  )
}
