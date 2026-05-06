"use client"

import { cn } from '@/lib/utils'
import { memo } from 'react'

interface DataItemProps {
  label: string
  value: string | number
  unit?: string
  trend?: 'up' | 'down' | 'stable'
  highlight?: boolean
}

function DataItem({ label, value, unit, trend, highlight }: DataItemProps) {
  return (
    <div className={cn(
      "flex flex-col p-2 rounded-lg bg-secondary/30 border border-border/50",
      highlight && "border-primary/50 bg-primary/10"
    )}>
      <span className="text-xs text-muted-foreground uppercase tracking-wider">{label}</span>
      <div className="flex items-baseline gap-1 mt-0.5">
        <span className={cn(
          "text-lg font-mono font-bold",
          highlight ? "text-primary" : "text-foreground"
        )}>
          {typeof value === 'number' ? value.toFixed(2) : value}
        </span>
        {unit && <span className="text-xs text-muted-foreground">{unit}</span>}
        {trend && (
          <span className={cn(
            "ml-auto text-xs",
            trend === 'up' && "text-green-400",
            trend === 'down' && "text-red-400",
            trend === 'stable' && "text-muted-foreground"
          )}>
            {trend === 'up' && '↑'}
            {trend === 'down' && '↓'}
            {trend === 'stable' && '→'}
          </span>
        )}
      </div>
    </div>
  )
}

interface AttitudeDisplayProps {
  pitch: number
  iimY: number
  roll: number
}

export function AttitudeDisplay({ pitch, iimY, roll }: AttitudeDisplayProps) {
  return (
    <div className="grid grid-cols-3 gap-2 mb-2">
      <div className="text-center p-2 rounded bg-secondary/30 border border-border/50">
        <div className="text-xs text-muted-foreground">Pitch</div>
        <div className="text-base font-mono font-bold text-foreground">{pitch.toFixed(1)}°</div>
      </div>
      <div className="text-center p-2 rounded bg-secondary/30 border border-border/50">
        <div className="text-xs text-muted-foreground">IIM Y</div>
        <div className="text-base font-mono font-bold text-foreground">{iimY.toFixed(0)}</div>
      </div>
      <div className="text-center p-2 rounded bg-secondary/30 border border-border/50">
        <div className="text-xs text-muted-foreground">Roll</div>
        <div className="text-base font-mono font-bold text-foreground">{roll.toFixed(1)}°</div>
      </div>
    </div>
  )
}

interface DataPanelProps {
  title: string
  children: React.ReactNode
  className?: string
}

export function DataPanel({ title, children, className }: DataPanelProps) {
  return (
    <div className={cn(
      "flex flex-col rounded-lg border border-border bg-card/50 overflow-hidden",
      className
    )}>
      <div className="px-3 py-1.5 border-b border-border bg-secondary/20">
        <h3 className="text-sm font-semibold text-primary uppercase tracking-wider">{title}</h3>
      </div>
      <div className="flex-1 p-2 overflow-hidden min-h-0">
        {children}
      </div>
    </div>
  )
}

interface TelemetryGridProps {
  altitude: number
  gnssAltitude: number
  velocity: number
  adxlY: number
  iimY: number
  fsmState: number
  packetNumber: number
  pressureHpa: number
  mach: number
  verticalVelocity: number
}

function TelemetryGridComponent({
  altitude,
  gnssAltitude,
  velocity,
  adxlY,
  iimY,
  fsmState,
  packetNumber,
  pressureHpa,
  mach,
  verticalVelocity,
}: TelemetryGridProps) {
  return (
    <div className="grid grid-cols-2 gap-2 h-full content-start">
      <DataItem
        label="Baro Altitude"
        value={(altitude / 1000).toFixed(2)}
        unit="km"
        highlight
        trend={verticalVelocity > 0 ? 'up' : verticalVelocity < 0 ? 'down' : 'stable'}
      />
      <DataItem
        label="Vertical Vel."
        value={verticalVelocity.toFixed(1)}
        unit="m/s"
        trend={verticalVelocity > 0 ? 'up' : 'down'}
      />
      <DataItem
        label="Velocity"
        value={velocity.toFixed(2)}
        unit="m/s"
      />
      <DataItem
        label="GNSS Altitude"
        value={gnssAltitude.toFixed(0)}
        unit="m"
      />
      <DataItem
        label="ADXL Y"
        value={adxlY.toFixed(0)}
      />
      <DataItem
        label="IIM Y"
        value={iimY.toFixed(0)}
      />
      <DataItem
        label="Mach"
        value={mach.toFixed(2)}
        unit="M"
        highlight={mach > 1}
      />
      <DataItem
        label="Pressure"
        value={pressureHpa.toFixed(0)}
        unit="hPa"
      />
      <DataItem
        label="FSM State"
        value={fsmState.toFixed(0)}
      />
      <DataItem
        label="Packet"
        value={packetNumber.toFixed(0)}
      />
    </div>
  )
}

export const TelemetryGrid = memo(TelemetryGridComponent)
