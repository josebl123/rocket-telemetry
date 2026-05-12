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
        batteryLevel={telemetry.batteryLevel}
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
                  size={120}
                />
                <SpeedDial
                  value={Math.abs(telemetry.adxlY)}
                  maxValue={2000}
                  unit="raw"
                  label="ADXL Y"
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
              gnssAltitude={telemetry.gnssAltitude}
              velocity={telemetry.velocity}
              adxlY={telemetry.adxlY}
              iimY={telemetry.iimY}
              fsmState={telemetry.fsmState}
              packetNumber={telemetry.packetNumber}
              pressureHpa={telemetry.pressureHpa}
              mach={telemetry.mach}
              verticalVelocity={telemetry.verticalVelocity}
            />
          </DataPanel>
          
          {/* Mission Controls */}
          <div className="flex gap-2 h-10">
            <Button 
              variant="outline" 
              size="sm" 
              onClick={togglePause}
              className="flex-1 hover:text-white/80"
            >
              {isRunning ? <Pause className="w-4 h-4 mr-2" /> : <Play className="w-4 h-4 mr-2" />}
              {isRunning ? 'Pause Stream' : 'Resume Stream'}
            </Button>
            <Button 
              variant="outline" 
              size="sm" 
              onClick={resetMission}
              className="flex-1 hover:text-white/80"
            >
              <RotateCcw className="w-4 h-4 mr-2" />
              Reset Trace
            </Button>
            {commandsEnabled && <CommandDialog className="flex-1 hover:text-white/80" />}
          </div>
        </div>

        {/* Right Column: Vehicle Attitude with 3D Rocket */}
        <DataPanel title="Vehicle Attitude" className="col-span-3 row-span-6">
          <div className="h-full flex flex-col">
            <AttitudeDisplay
              pitch={telemetry.pitch}
              iimY={telemetry.iimY}
              roll={telemetry.roll}
            />
            <div className="flex-1 min-h-0">
              <RocketModel
                pitch={telemetry.pitch}
                yaw={telemetry.yaw}
                roll={telemetry.roll}
              />
            </div>
          </div>
        </DataPanel>
      </div>
    </div>
  )
}
