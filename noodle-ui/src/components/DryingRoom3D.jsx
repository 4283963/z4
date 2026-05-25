import React, { useEffect, useRef, useMemo } from 'react'
import * as echarts from 'echarts'
import 'echarts-gl'

const TEMP_MIN = 20
const TEMP_MAX = 70
const HUMID_MIN = 30
const HUMID_MAX = 90

function tempColor(t) {
  if (t < 30) return '#3b82f6'
  if (t < 45) return '#22c55e'
  if (t < 55) return '#f59e0b'
  return '#ef4444'
}

function itemOpacity(h) {
  if (h > 80) return 0.95
  if (h > 70) return 0.8
  if (h > 60) return 0.65
  return 0.5
}

export default function DryingRoom3D({ readings, selectedSensor, onSelect }) {
  const chartRef = useRef(null)
  const instanceRef = useRef(null)

  const gridBounds = useMemo(() => {
    if (readings.length === 0) return { maxX: 4, maxY: 3, maxZ: 3 }
    let maxX = 0, maxY = 0, maxZ = 0
    for (const r of readings) {
      if (r.grid_x > maxX) maxX = r.grid_x
      if (r.grid_y > maxY) maxY = r.grid_y
      if (r.grid_z > maxZ) maxZ = r.grid_z
    }
    return {
      maxX: Math.max(maxX, 1),
      maxY: Math.max(maxY, 1),
      maxZ: Math.max(maxZ, 1),
    }
  }, [readings])

  const chartData = useMemo(() => {
    const sorted = [...readings].sort((a, b) => {
      if (a.grid_x !== b.grid_x) return a.grid_x - b.grid_x
      if (a.grid_y !== b.grid_y) return a.grid_y - b.grid_y
      return a.grid_z - b.grid_z
    })
    return sorted.map((r) => ({
      name: `传感器 #${r.sensor_id}`,
      value: [r.grid_x, r.grid_z, r.grid_y, r.temperature_c],
      sensorId: r.sensor_id,
      temperature: r.temperature_c,
      humidity: r.humidity_pct,
      gridX: r.grid_x,
      gridY: r.grid_y,
      gridZ: r.grid_z,
      itemStyle: {
        color: tempColor(r.temperature_c),
        opacity: itemOpacity(r.humidity_pct),
      },
    }))
  }, [readings])

  useEffect(() => {
    if (!chartRef.current) return

    if (!instanceRef.current) {
      instanceRef.current = echarts.init(chartRef.current)
      instanceRef.current.on('click', (params) => {
        if (params.data && params.data.sensorId != null && onSelect) {
          onSelect(params.data.sensorId)
        }
      })
    }

    const option = {
      tooltip: {
        formatter: (params) => {
          const d = params.data
          if (!d) return ''
          return `
            <b>${d.name}</b><br/>
            温度: <b>${d.temperature?.toFixed(1)}°C</b><br/>
            湿度: <b>${d.humidity?.toFixed(1)}%</b><br/>
            坐标: (${d.gridX}, ${d.gridY}, ${d.gridZ})
          `
        },
      },
      visualMap: {
        show: true,
        dimension: 3,
        min: TEMP_MIN,
        max: TEMP_MAX,
        calculable: true,
        position: 'left',
        text: ['高温', '低温'],
        textStyle: { color: '#e6edf3' },
        inRange: {
          color: ['#3b82f6', '#22c55e', '#f59e0b', '#ef4444'],
        },
        left: 10,
        bottom: 40,
        itemWidth: 15,
        itemHeight: 120,
      },
      xAxis3D: {
        type: 'value',
        name: 'X (横向)',
        nameTextStyle: { color: '#8b949e', fontSize: 11 },
        min: 0,
        max: Math.max(gridBounds.maxX + 1, 3),
        interval: 1,
        axisLabel: { color: '#8b949e', fontSize: 10 },
        axisLine: { lineStyle: { color: '#30363d' } },
        splitLine: { lineStyle: { color: '#21262d' } },
      },
      yAxis3D: {
        type: 'value',
        name: 'Z (纵深)',
        nameTextStyle: { color: '#8b949e', fontSize: 11 },
        min: 0,
        max: Math.max(gridBounds.maxZ + 1, 3),
        interval: 1,
        axisLabel: { color: '#8b949e', fontSize: 10 },
        axisLine: { lineStyle: { color: '#30363d' } },
        splitLine: { lineStyle: { color: '#21262d' } },
      },
      zAxis3D: {
        type: 'value',
        name: 'Y (高度)',
        nameTextStyle: { color: '#8b949e', fontSize: 11 },
        min: 0,
        max: Math.max(gridBounds.maxY + 1, 3),
        interval: 1,
        axisLabel: { color: '#8b949e', fontSize: 10 },
        axisLine: { lineStyle: { color: '#30363d' } },
        splitLine: { lineStyle: { color: '#21262d' } },
      },
      grid3D: {
        boxWidth: 140,
        boxDepth: 100,
        boxHeight: 80,
        viewControl: {
          autoRotate: false,
          distance: 220,
          alpha: 20,
          beta: 40,
        },
        light: {
          main: {
            intensity: 1.2,
            shadow: true,
          },
          ambient: {
            intensity: 0.6,
          },
        },
        environment: '#0f1419',
        axisPointer: {
          lineStyle: { color: '#58a6ff' },
          labelStyle: { color: '#e6edf3' },
        },
      },
      series: [
        {
          type: 'scatter3D',
          symbolSize: 18,
          data: chartData,
          emphasis: {
            itemStyle: {
              borderColor: '#58a6ff',
              borderWidth: 3,
            },
            scale: 1.5,
          },
          select: {
            itemStyle: {
              borderColor: '#f0f6fc',
              borderWidth: 4,
            },
          },
          selectedMode: 'single',
          encode: {
            x: 0,
            y: 1,
            z: 2,
            tooltip: [0, 1, 2],
          },
        },
      ],
    }

    instanceRef.current.setOption(option, true)

    const handleResize = () => instanceRef.current?.resize()
    window.addEventListener('resize', handleResize)

    return () => {
      window.removeEventListener('resize', handleResize)
    }
  }, [chartData, gridBounds, selectedSensor, onSelect])

  useEffect(() => {
    return () => {
      instanceRef.current?.dispose()
      instanceRef.current = null
    }
  }, [])

  return (
    <div
      ref={chartRef}
      className="chart-container"
      style={{ width: '100%', height: 560 }}
    />
  )
}
