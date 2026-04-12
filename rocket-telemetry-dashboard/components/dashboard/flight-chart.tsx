"use client"

import { memo, useMemo } from 'react'
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  ResponsiveContainer,
  Legend,
  Tooltip,
} from 'recharts'
import type { HistoricalData } from '@/hooks/use-telemetry'

interface FlightChartProps {
  data: HistoricalData[]
}

function FlightChartComponent({ data }: FlightChartProps) {
  // Format data for the chart - keep last 60 seconds for better readability
  const chartData = useMemo(() => data.slice(-60).map(d => ({
    time: d.time,
    altitude: d.altitude / 1000, // Convert to km
    velocity: d.velocity / 100, // Scale for visibility
    acceleration: d.acceleration,
  })), [data])

  return (
    <div className="w-full h-full">
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={chartData} margin={{ top: 10, right: 10, left: 0, bottom: 0 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="rgba(100, 200, 200, 0.1)" />
          <XAxis 
            dataKey="time" 
            stroke="#64748b"
            fontSize={10}
            tickFormatter={(value) => `${value}s`}
          />
          <YAxis 
            yAxisId="altitude"
            stroke="#22d3d3"
            fontSize={10}
            tickFormatter={(value) => `${value}km`}
          />
          <YAxis 
            yAxisId="velocity"
            orientation="right"
            stroke="#f59e0b"
            fontSize={10}
            hide
          />
          <Tooltip 
            contentStyle={{ 
              backgroundColor: 'rgba(15, 23, 42, 0.95)', 
              border: '1px solid rgba(100, 200, 200, 0.2)',
              borderRadius: '8px',
              fontSize: '12px',
            }}
            labelStyle={{ color: '#94a3b8' }}
            formatter={(value: number, name: string) => {
              if (name === 'altitude') return [`${(value * 1000).toFixed(0)} m`, 'Altitude']
              if (name === 'velocity') return [`${(value * 100).toFixed(0)} m/s`, 'Velocity']
              if (name === 'acceleration') return [`${value.toFixed(1)} m/s²`, 'Acceleration']
              return [value, name]
            }}
            labelFormatter={(label) => `T+ ${label}s`}
          />
          <Legend 
            wrapperStyle={{ fontSize: '11px' }}
            formatter={(value) => {
              if (value === 'altitude') return 'Altitude (km)'
              if (value === 'velocity') return 'Velocity (×100 m/s)'
              if (value === 'acceleration') return 'Accel (m/s²)'
              return value
            }}
          />
          <Line
            yAxisId="altitude"
            type="monotone"
            dataKey="altitude"
            stroke="#22d3d3"
            strokeWidth={2}
            dot={false}
            activeDot={{ r: 4 }}
          />
          <Line
            yAxisId="velocity"
            type="monotone"
            dataKey="velocity"
            stroke="#f59e0b"
            strokeWidth={2}
            dot={false}
            activeDot={{ r: 4 }}
          />
          <Line
            yAxisId="velocity"
            type="monotone"
            dataKey="acceleration"
            stroke="#a855f7"
            strokeWidth={2}
            dot={false}
            activeDot={{ r: 4 }}
          />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}

export const FlightChart = memo(FlightChartComponent)
