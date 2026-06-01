"use client"

import { cn } from '@/lib/utils'
import { memo } from 'react'

interface DataItemProps {
  label: string
  value: string | number
  unit?: string
  precision?: number
  trend?: 'up' | 'down' | 'stable'
  highlight?: boolean
  derived?: boolean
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

function DataItem({ label, value, unit, precision = 2, trend, highlight, derived }: DataItemProps) {
  return (
    <div className={cn(
      "flex flex-col p-2 rounded-lg bg-secondary/30 border border-border/50",
      highlight && "border-primary/50 bg-primary/10"
    )}>
      <div className="flex items-center gap-1">
        <span className="text-xs text-muted-foreground uppercase tracking-wider">{label}</span>
        {derived && <DerivedBadge />}
      </div>
      <div className="flex items-baseline gap-1 mt-0.5">
        <span className={cn(
          "text-lg font-mono font-bold",
          highlight ? "text-primary" : "text-foreground"
        )}>
          {typeof value === 'number' ? value.toFixed(precision) : value}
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
  gyroX: number
  gyroY: number
  gyroZ: number
}

export function AttitudeDisplay({ gyroX, gyroY, gyroZ }: AttitudeDisplayProps) {
  return (
    <div className="grid grid-cols-3 gap-2 mb-2">
      <div className="text-center p-2 rounded bg-secondary/30 border border-border/50">
        <div className="text-xs text-muted-foreground">Gyro X</div>
        <div className="text-sm font-mono font-bold text-foreground">{gyroX.toFixed(1)}°/s</div>
      </div>
      <div className="text-center p-2 rounded bg-secondary/30 border border-border/50">
        <div className="text-xs text-muted-foreground">Gyro Y</div>
        <div className="text-sm font-mono font-bold text-foreground">{gyroY.toFixed(1)}°/s</div>
      </div>
      <div className="text-center p-2 rounded bg-secondary/30 border border-border/50">
        <div className="text-xs text-muted-foreground">Gyro Z</div>
        <div className="text-sm font-mono font-bold text-foreground">{gyroZ.toFixed(1)}°/s</div>
      </div>
    </div>
  )
}

interface DataPanelProps {
  title: string
  children: React.ReactNode
  className?: string
  derived?: boolean
}

export function DataPanel({ title, children, className, derived }: DataPanelProps) {
  return (
    <div className={cn(
      "flex flex-col rounded-lg border border-border bg-card/50 overflow-hidden",
      className
    )}>
      <div className="flex items-center gap-2 px-3 py-1.5 border-b border-border bg-secondary/20">
        <h3 className="text-sm font-semibold text-primary uppercase tracking-wider">{title}</h3>
        {derived && <DerivedBadge />}
      </div>
      <div className="flex-1 p-2 overflow-hidden min-h-0">
        {children}
      </div>
    </div>
  )
}

interface TelemetryGridProps {
  altitude: number
  velocity: number
  gnssHorizontalAccuracy: number
  gnssVerticalAccuracy: number
  verticalVelocity: number
}

function TelemetryGridComponent({
  altitude,
  velocity,
  gnssHorizontalAccuracy,
  gnssVerticalAccuracy,
  verticalVelocity,
}: TelemetryGridProps) {
  return (
    <div className="grid grid-cols-2 gap-2 h-full content-start">
      <DataItem
        label="Altitude"
        value={altitude}
        unit="m"
        precision={1}
        highlight
        trend={verticalVelocity > 0 ? 'up' : verticalVelocity < 0 ? 'down' : 'stable'}
      />
      <DataItem
        label="Vertical Vel."
        value={verticalVelocity}
        unit="m/s"
        precision={1}
        trend={verticalVelocity > 0 ? 'up' : verticalVelocity < 0 ? 'down' : 'stable'}
        derived
      />
      <DataItem
        label="Ground Speed"
        value={velocity}
        unit="m/s"
        precision={2}
      />
      <DataItem
        label="GNSS H Acc"
        value={gnssHorizontalAccuracy}
        unit="m"
        precision={2}
      />
      <DataItem
        label="GNSS V Acc"
        value={gnssVerticalAccuracy}
        unit="m"
        precision={2}
      />
    </div>
  )
}

export const TelemetryGrid = memo(TelemetryGridComponent)
