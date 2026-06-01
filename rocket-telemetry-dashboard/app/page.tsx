"use client"

import dynamic from 'next/dynamic'
import { useTelemetry } from '@/hooks/use-telemetry'
import { StatusBar } from '@/components/dashboard/status-bar'
import { SpeedDial, TempGauge, PressureGauge } from '@/components/dashboard/speed-dial'
import { FlightChart } from '@/components/dashboard/flight-chart'
import { CommandDialog } from '@/components/dashboard/command-dialog'
import { 
  DataPanel, 
  AttitudeDisplay, 
  TelemetryGrid,
} from '@/components/dashboard/data-panel'
import { Button } from '@/components/ui/button'
import { RotateCcw, Pause, Play } from 'lucide-react'

// Dynamic imports for components that need browser APIs
const RocketModel = dynamic(
  () => import('@/components/dashboard/rocket-model').then(mod => mod.RocketModel),
  { ssr: false, loading: () => <div className="w-full h-full flex items-center justify-center text-muted-foreground">Loading 3D Model...</div> }
)

const FlightMap = dynamic(
  () => import('@/components/dashboard/flight-map').then(mod => mod.FlightMap),
  { ssr: false, loading: () => <div className="w-full h-full flex items-center justify-center text-muted-foreground">Loading Map...</div> }
)

export default function Dashboard() {
  const {
    telemetry,
    phase,
    history,
    flightPath,
    isConnected,
    missionTime,
    isRunning,
    commandsEnabled,
    resetMission,
    togglePause,
    launchPosition,
  } = useTelemetry()

  if (!telemetry) {
    return (
      <div className="h-screen w-screen flex items-center justify-center bg-background">
        <div className="text-center">
          <div className="w-16 h-16 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-4" />
          <p className="text-muted-foreground">Initializing Telemetry Systems...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="h-screen w-screen flex flex-col overflow-hidden bg-background">
      {/* Status Bar */}
      <StatusBar
        phase={phase}
        missionTime={missionTime}
        satellites={telemetry.satellites}
        isConnected={isConnected}
        signalStrength={telemetry.signalStrength}
        batteryVoltage={telemetry.batteryVoltage}
        connectionStatus={telemetry.connectionStatus}
      />

      {/* Main Dashboard Grid */}
      <div className="flex-1 p-2 grid grid-cols-12 grid-rows-6 gap-2 min-h-0">
        
        {/* Left Column: Map + Gauges */}
        <div className="col-span-4 row-span-6 flex flex-col gap-2">
          {/* Flight Tracker / Map */}
          <DataPanel title="Flight Tracker" className="flex-2">
            <FlightMap
              currentPosition={[telemetry.latitude, telemetry.longitude]}
              flightPath={flightPath}
              launchPosition={launchPosition}
              latitude={telemetry.latitude}
              longitude={telemetry.longitude}
            />
          </DataPanel>
          
          {/* Gauges Panel */}
          <DataPanel title="Flight Metrics" className="flex-[1.5]">
            <div className="h-full flex flex-col">
              <div className="flex-1 flex items-center justify-around">
                <SpeedDial
                  value={telemetry.velocity}
                  maxValue={300}
                  unit="m/s"
                  label="Velocity"
                  secondaryValue={telemetry.mach}
                  secondaryLabel="Mach"
                  secondaryDerived
                  size={120}
                />
                <SpeedDial
                  value={telemetry.adxlMagnitude}
                  maxValue={30}
                  unit="g"
                  label="ADXL |a|"
                  derived
                  size={120}
                />
              </div>
              <div className="space-y-1 mt-auto">
                <TempGauge value={telemetry.temperature} />
                <PressureGauge value={telemetry.pressure} />
              </div>
            </div>
          </DataPanel>
        </div>

        {/* Center Column: Chart + Telemetry Data */}
        <div className="col-span-5 row-span-6 flex flex-col gap-2">
          {/* Flight Dynamics Chart */}
          <DataPanel title="Flight Dynamics" className="flex-[1.2]">
            <FlightChart data={history} />
          </DataPanel>
          
          {/* Telemetry Data */}
          <DataPanel title="Telemetry Data" className="flex-1">
            <TelemetryGrid
              altitude={telemetry.altitude}
              velocity={telemetry.velocity}
              gnssHorizontalAccuracy={telemetry.gnssHorizontalAccuracy}
              gnssVerticalAccuracy={telemetry.gnssVerticalAccuracy}
              verticalVelocity={telemetry.verticalVelocity}
            />
          </DataPanel>
        </div>

        {/* Right Column: Vehicle Attitude with 3D Rocket */}
        <DataPanel title="Vehicle Attitude" className="col-span-3 row-span-6" derived>
          <div className="h-full flex flex-col">
            <AttitudeDisplay
              gyroX={telemetry.imuGyroX}
              gyroY={telemetry.imuGyroY}
              gyroZ={telemetry.imuGyroZ}
            />
            <div className="flex-1 min-h-0">
              <RocketModel
                attitudeQuaternion={telemetry.attitudeQuaternion}
              />
            </div>
          </div>
        </DataPanel>
      </div>

      <div className="fixed bottom-4 right-4 z-50 flex items-center gap-2">
        <Button
          variant="outline"
          size="icon"
          onClick={togglePause}
          className="h-10 w-10 bg-background/85 backdrop-blur hover:text-white/80"
          title={isRunning ? 'Pause Stream' : 'Resume Stream'}
          aria-label={isRunning ? 'Pause Stream' : 'Resume Stream'}
        >
          {isRunning ? <Pause className="w-4 h-4" /> : <Play className="w-4 h-4" />}
        </Button>
        <Button
          variant="outline"
          size="icon"
          onClick={resetMission}
          className="h-10 w-10 bg-background/85 backdrop-blur hover:text-white/80"
          title="Reset Trace"
          aria-label="Reset Trace"
        >
          <RotateCcw className="w-4 h-4" />
        </Button>
        {commandsEnabled && <CommandDialog className="h-10 bg-background/85 backdrop-blur hover:text-white/80" compact />}
      </div>
    </div>
  )
}
