"use client"

import { useEffect, useRef, memo } from 'react'

interface SpeedDialProps {
  value: number
  maxValue: number
  unit: string
  label: string
  secondaryValue?: number
  secondaryLabel?: string
  size?: number
  derived?: boolean
  secondaryDerived?: boolean
}

function DerivedBadge() {
  return (
    <span
      className="rounded border border-primary/30 px-1 py-0 text-[9px] font-semibold text-primary/80"
      title="Derived"
    >
      DER
    </span>
  )
}

function SpeedDialComponent({
  value,
  maxValue,
  unit,
  label,
  secondaryValue,
  secondaryLabel,
  size = 140,
  derived,
  secondaryDerived,
}: SpeedDialProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  
  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    
    const dpr = window.devicePixelRatio || 1
    canvas.width = size * dpr
    canvas.height = size * dpr
    canvas.style.width = `${size}px`
    canvas.style.height = `${size}px`
    ctx.scale(dpr, dpr)
    
    const centerX = size / 2
    const centerY = size / 2
    const radius = size * 0.38
    
    // Clear canvas
    ctx.clearRect(0, 0, size, size)
    
    // Draw outer ring
    ctx.beginPath()
    ctx.arc(centerX, centerY, radius + 6, 0, Math.PI * 2)
    ctx.strokeStyle = 'rgba(100, 200, 200, 0.1)'
    ctx.lineWidth = 1.5
    ctx.stroke()
    
    // Draw background arc
    const startAngle = 0.75 * Math.PI
    const endAngle = 2.25 * Math.PI
    
    ctx.beginPath()
    ctx.arc(centerX, centerY, radius, startAngle, endAngle)
    ctx.strokeStyle = 'rgba(100, 200, 200, 0.15)'
    ctx.lineWidth = 8
    ctx.lineCap = 'round'
    ctx.stroke()
    
    // Draw tick marks
    const numTicks = 10
    for (let i = 0; i <= numTicks; i++) {
      const angle = startAngle + (i / numTicks) * (endAngle - startAngle)
      const innerRadius = radius - 14
      const outerRadius = radius - 8
      
      ctx.beginPath()
      ctx.moveTo(
        centerX + Math.cos(angle) * innerRadius,
        centerY + Math.sin(angle) * innerRadius
      )
      ctx.lineTo(
        centerX + Math.cos(angle) * outerRadius,
        centerY + Math.sin(angle) * outerRadius
      )
      ctx.strokeStyle = 'rgba(100, 200, 200, 0.4)'
      ctx.lineWidth = i % 5 === 0 ? 1.5 : 0.75
      ctx.stroke()
    }
    
    // Draw value arc
    const valueRatio = Math.min(Math.max(0, value / maxValue), 1)
    const valueEndAngle = startAngle + valueRatio * (endAngle - startAngle)
    
    // Create gradient for value arc
    const gradient = ctx.createLinearGradient(
      centerX - radius, centerY,
      centerX + radius, centerY
    )
    gradient.addColorStop(0, '#22d3d3')
    gradient.addColorStop(0.5, '#10b981')
    gradient.addColorStop(1, valueRatio > 0.8 ? '#ef4444' : '#22d3d3')
    
    ctx.beginPath()
    ctx.arc(centerX, centerY, radius, startAngle, valueEndAngle)
    ctx.strokeStyle = gradient
    ctx.lineWidth = 8
    ctx.lineCap = 'round'
    ctx.stroke()
    
    // Draw glow effect
    ctx.shadowColor = '#22d3d3'
    ctx.shadowBlur = 10
    ctx.beginPath()
    ctx.arc(centerX, centerY, radius, startAngle, valueEndAngle)
    ctx.strokeStyle = 'rgba(34, 211, 211, 0.3)'
    ctx.lineWidth = 8
    ctx.stroke()
    ctx.shadowBlur = 0
    
    // Draw needle
    const needleAngle = startAngle + valueRatio * (endAngle - startAngle)
    const needleLength = radius - 10
    
    ctx.beginPath()
    ctx.moveTo(centerX, centerY)
    ctx.lineTo(
      centerX + Math.cos(needleAngle) * needleLength,
      centerY + Math.sin(needleAngle) * needleLength
    )
    ctx.strokeStyle = '#ffffff'
    ctx.lineWidth = 1.5
    ctx.lineCap = 'round'
    ctx.stroke()
    
    // Draw center circle
    ctx.beginPath()
    ctx.arc(centerX, centerY, 5, 0, Math.PI * 2)
    ctx.fillStyle = '#1a2332'
    ctx.fill()
    ctx.strokeStyle = '#22d3d3'
    ctx.lineWidth = 1.5
    ctx.stroke()
    
  }, [value, maxValue, size])
  
  return (
    <div className="flex flex-col items-center">
      <div className="relative">
        <canvas ref={canvasRef} style={{ width: size, height: size }} />
        <div className="absolute bottom-3 right-1/2 left-1/2 flex flex-col items-center justify-center pt-4">
          <div className="text-sm font-mono font-bold text-foreground">
            {value.toFixed(0)}
          </div>
          <div className="text-xs text-muted-foreground">{unit}</div>
        </div>
      </div>
      <div className="mt-0.5 flex items-center gap-1 text-xs font-medium text-primary">
        <span>{label}</span>
        {derived && <DerivedBadge />}
      </div>
      {secondaryValue !== undefined && secondaryLabel && (
        <div className="flex items-center gap-1 text-xs text-muted-foreground">
          {secondaryLabel}: <span className="text-foreground font-mono">{secondaryValue.toFixed(2)}</span>
          {secondaryDerived && <DerivedBadge />}
        </div>
      )}
    </div>
  )
}

export const SpeedDial = memo(SpeedDialComponent)

// Temperature gauge with color gradient from cold to hot
interface TempGaugeProps {
  value: number
  min?: number
  max?: number
}

function TempGaugeComponent({ value, min = -80, max = 50 }: TempGaugeProps) {
  const percentage = Math.min(100, Math.max(0, ((value - min) / (max - min)) * 100))
  
  // Color based on temperature
  const getColor = () => {
    if (value < -20) return '#3b82f6' // Blue for cold
    if (value < 0) return '#06b6d4' // Cyan
    if (value < 20) return '#22c55e' // Green
    if (value < 35) return '#eab308' // Yellow
    return '#ef4444' // Red for hot
  }
  
  return (
    <div className="flex flex-col items-center p-2">
      <div className="text-xs text-muted-foreground mb-1">Temperature</div>
      <div className="relative w-full h-3 bg-secondary/30 rounded-full overflow-hidden border border-border/50">
        <div 
          className="absolute h-full rounded-full transition-all duration-300"
          style={{ 
            width: `${percentage}%`,
            background: `linear-gradient(to right, #3b82f6, #06b6d4, #22c55e, #eab308, #ef4444)`,
          }}
        />
        <div 
          className="absolute h-full w-1 bg-white rounded-full shadow-lg transition-all duration-300"
          style={{ left: `calc(${percentage}% - 2px)` }}
        />
      </div>
      <div className="flex justify-between w-full text-xs mt-1">
        <span className="text-blue-400">-80°C</span>
        <span className="font-mono font-bold" style={{ color: getColor() }}>{value.toFixed(1)}°C</span>
        <span className="text-red-400">50°C</span>
      </div>
    </div>
  )
}

export const TempGauge = memo(TempGaugeComponent)

// Pressure gauge - vertical bar style
interface PressureGaugeProps {
  value: number
  max?: number
}

function PressureGaugeComponent({ value, max = 101.325 }: PressureGaugeProps) {
  const percentage = Math.min(100, Math.max(0, (value / max) * 100))
  
  return (
    <div className="flex flex-col items-center p-2">
      <div className="text-xs text-muted-foreground mb-1">Pressure</div>
      <div className="relative w-full h-3 bg-secondary/30 rounded-full overflow-hidden border border-border/50">
        <div 
          className="absolute h-full rounded-full transition-all duration-300"
          style={{ 
            width: `${percentage}%`,
            background: 'linear-gradient(to right, #22d3d3, #10b981)',
          }}
        />
      </div>
      <div className="flex justify-between w-full text-xs mt-1">
        <span className="text-muted-foreground">0</span>
        <span className="font-mono font-bold text-primary">{value.toFixed(1)} kPa</span>
        <span className="text-muted-foreground">101</span>
      </div>
    </div>
  )
}

export const PressureGauge = memo(PressureGaugeComponent)
