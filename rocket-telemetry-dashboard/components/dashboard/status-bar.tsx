"use client"

import { memo } from 'react'
import { Satellite, Wifi, Battery, Clock } from 'lucide-react'
import { cn } from '@/lib/utils'

interface StatusBarProps {
  missionTime: number
  phase: string
  satellites: number
  isConnected: boolean
  signalStrength: number
  batteryLevel: number
  connectionStatus: string
}

function formatMissionTime(seconds: number): string {
  const hrs = Math.floor(seconds / 3600)
  const mins = Math.floor((seconds % 3600) / 60)
  const secs = Math.floor(seconds % 60)
  const ms = Math.floor((seconds % 1) * 100)
  
  if (hrs > 0) {
    return `${hrs.toString().padStart(2, '0')}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
  }
  return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}.${ms.toString().padStart(2, '0')}`
}

function StatusBarComponent({ missionTime, satellites, isConnected, signalStrength, batteryLevel, phase, connectionStatus }: StatusBarProps) {
  const linkLabel = isConnected ? connectionStatus : 'OFFLINE'

  const getBatteryColor = () => {
    if (batteryLevel > 50) return 'text-green-400'
    if (batteryLevel > 20) return 'text-yellow-400'
    return 'text-red-400'
  }

  const getSignalBars = () => {
    const bars = isConnected ? Math.ceil(signalStrength / 25) : 0
    return Array.from({ length: 4 }, (_, i) => (
      <div
        key={i}
        className={cn(
          "w-1 rounded-sm transition-all",
          i < bars ? "bg-primary" : "bg-muted-foreground/30"
        )}
        style={{ height: `${(i + 1) * 4 + 4}px` }}
      />
    ))
  }

  const getPhaseColor = () => {
    switch (phase) {
      case 'Ignition': return 'text-red-400'
      case 'Ascent': return 'text-orange-400'
      case 'MaxQ': return 'text-yellow-400'
      case 'MECO': return 'text-green-400'
      case 'Coast': return 'text-blue-400'
      case 'Descent': return 'text-purple-400'
      case 'Disconnected': return 'text-red-400'
      case 'Waiting': return 'text-yellow-400'
      case 'Stale': return 'text-yellow-400'
      default: return 'text-muted-foreground'
    }
  }

  return (
    <div className="flex items-center justify-between px-6 py-3 bg-card/50 border-b border-border">
      {/* Mission Time */}
      <div className="flex items-center gap-3">
        <Clock className="w-4 h-4 text-muted-foreground" />
        <div className="text-center">
          <div className="text-xs text-muted-foreground uppercase tracking-wider">T+</div>
          <div className="text-lg font-mono font-semibold text-foreground">
            {formatMissionTime(missionTime)}
          </div>
        </div>
      </div>

      {/* Satellites */}
      <div className="flex items-center gap-3">
        <Satellite className="w-4 h-4 text-muted-foreground" />
        <div className="text-center">
          <div className="text-xs text-muted-foreground uppercase tracking-wider">Satellites</div>
          <div className="text-lg font-mono font-semibold text-primary">
            {satellites}
          </div>
        </div>
      </div>

      {/* Flight Phase */}
      <div className="flex items-center gap-3">
        <div className="text-center">
          <div className="text-xs text-muted-foreground uppercase tracking-wider">Flight Phase</div>
          <p className={cn(
            "text-lg font-semibold text-center gap-2",
            getPhaseColor()
          )}>
            {phase}
          </p>
        </div>
      </div>

      {/* Signal Strength */}
      <div className="flex items-center gap-3">
        <Wifi className="w-4 h-4 text-muted-foreground" />
        <div className="text-center">
          <div className="text-xs text-muted-foreground uppercase tracking-wider">USB Link</div>
          <div className="flex items-center gap-2">
            <span className={cn("text-lg font-mono font-semibold", isConnected ? "text-primary" : "text-red-400")}>
              {linkLabel}
            </span>
            <div className="flex items-end gap-0.5 h-4">
              {getSignalBars()}
            </div>
          </div>
        </div>
      </div>

      {/* Battery */}
      <div className="flex items-center gap-3">
        <Battery className={cn("w-4 h-4", getBatteryColor())} />
        <div className="text-center">
          <div className="text-xs text-muted-foreground uppercase tracking-wider">Battery</div>
          <div className={cn("text-lg font-mono font-semibold", getBatteryColor())}>
            {batteryLevel.toFixed(0)}%
          </div>
        </div>
      </div>
    </div>
  )
}

export const StatusBar = memo(StatusBarComponent)
