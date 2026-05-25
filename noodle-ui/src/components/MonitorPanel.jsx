import React from 'react'

function tempClass(t) {
  if (t < 30) return ''
  if (t > 55) return 'danger'
  if (t > 45) return 'warn'
  return ''
}

function humidClass(h) {
  if (h > 80) return 'danger'
  if (h > 70) return 'warn'
  return ''
}

function formatTime(ts) {
  if (!ts) return '--'
  const d = new Date(ts)
  return d.toLocaleTimeString('zh-CN', { hour12: false })
}

export default function MonitorPanel({ readings, selectedSensor, onSelect, lastUpdate }) {
  return (
    <div className="monitor-panel">
      <h2>监测点列表</h2>

      <div className="legend">
        <div className="legend-item">
          <div className="legend-swatch" style={{ background: '#3b82f6' }} />
          <span>温度 &lt; 30°C（偏冷）</span>
        </div>
        <div className="legend-item">
          <div className="legend-swatch" style={{ background: '#22c55e' }} />
          <span>温度 30–45°C（正常）</span>
        </div>
        <div className="legend-item">
          <div className="legend-swatch" style={{ background: '#f59e0b' }} />
          <span>温度 45–55°C（偏高）</span>
        </div>
        <div className="legend-item">
          <div className="legend-swatch" style={{ background: '#ef4444' }} />
          <span>温度 &gt; 55°C（过热）</span>
        </div>
      </div>

      {readings.length === 0 ? (
        <div className="no-data">暂无监测数据</div>
      ) : (
        <div className="sensor-list">
          {readings.map((r) => (
            <div
              key={r.sensor_id}
              className={`sensor-card ${selectedSensor === r.sensor_id ? 'selected' : ''}`}
              onClick={() => onSelect?.(r.sensor_id)}
              style={{ cursor: 'pointer' }}
            >
              <div className="sensor-card-header">
                <span className="sensor-id">#{r.sensor_id}</span>
                <span className="sensor-grid">
                  ({r.grid_x}, {r.grid_y}, {r.grid_z})
                </span>
              </div>
              <div className="sensor-metrics">
                <div className="metric">
                  <span className="metric-label">温度</span>
                  <span className={`metric-value ${tempClass(r.temperature_c)}`}>
                    {r.temperature_c?.toFixed(1)}°C
                  </span>
                </div>
                <div className="metric">
                  <span className="metric-label">湿度</span>
                  <span className={`metric-value ${humidClass(r.humidity_pct)}`}>
                    {r.humidity_pct?.toFixed(1)}%
                  </span>
                </div>
              </div>
              <div style={{ fontSize: 11, color: '#8b949e', marginTop: 6 }}>
                {formatTime(r.timestamp_ms)}
              </div>
            </div>
          ))}
        </div>
      )}

      {lastUpdate && (
        <div style={{ marginTop: 16, fontSize: 12, color: '#8b949e', textAlign: 'right' }}>
          上次更新: {lastUpdate.toLocaleTimeString('zh-CN', { hour12: false })}
        </div>
      )}
    </div>
  )
}
