"use client"

import { useState, useEffect, useCallback, useRef } from 'react'

export interface TelemetryData {
  timestamp: number
  missionTime: number
  altitude: number
  velocity: number
  acceleration: number
  pitch: number
  yaw: number
  roll: number
  temperature: number
  pressure: number
  latitude: number
  longitude: number
  satellites: number
  signalStrength: number
  batteryLevel: number
  maxQ: number
  mach: number
  verticalVelocity: number
}

export interface HistoricalData {
  time: number
  altitude: number
  velocity: number
  acceleration: number
}

const LAUNCH_LAT = 28.5729
const LAUNCH_LNG = -80.6490

// Simulated flight phases
function getFlightPhase(missionTime: number): string {
  if (missionTime < 10) return 'Ignition'
  if (missionTime < 60) return 'Ascent'
  if (missionTime < 120) return 'MaxQ'
  if (missionTime < 180) return 'MECO'
  if (missionTime < 240) return 'Coast'
  return 'Descent'
}

// Smoothed noise that doesn't jitter as much
function smoothNoise(seed: number, amplitude: number = 1): number {
  return Math.sin(seed * 0.1) * amplitude * 0.5 + Math.sin(seed * 0.23) * amplitude * 0.3 + Math.sin(seed * 0.47) * amplitude * 0.2
}

// Generate realistic telemetry based on flight phase
function generateTelemetry(missionTime: number): Omit<TelemetryData, 'timestamp'> {
  const phase = getFlightPhase(missionTime)
  const noise = (amp: number = 1) => smoothNoise(missionTime * 10, amp)
  
  let altitude = 0
  let velocity = 0
  let acceleration = 0
  let pitch = 90
  let yaw = 0
  let roll = 0
  let verticalVelocity = 0
  
  switch (phase) {
    case 'Ignition':
      altitude = Math.max(0, missionTime * 10 + noise(2))
      velocity = Math.max(0, missionTime * 15 + noise(3))
      acceleration = 15 + noise(1)
      pitch = 90 - missionTime * 0.5
      verticalVelocity = velocity * 0.95
      break
    case 'Ascent':
      altitude = Math.max(0, 100 + (missionTime - 10) * 200 + noise(5))
      velocity = Math.max(0, 150 + (missionTime - 10) * 30 + noise(5))
      acceleration = 25 + Math.sin(missionTime * 0.1) * 5 + noise(1)
      pitch = 85 - (missionTime - 10) * 0.8
      yaw = Math.sin(missionTime * 0.05) * 3 + noise(0.5)
      roll = Math.sin(missionTime * 0.08) * 5 + noise(1)
      verticalVelocity = velocity * Math.cos((90 - pitch) * Math.PI / 180)
      break
    case 'MaxQ':
      altitude = Math.max(0, 10100 + (missionTime - 60) * 300 + noise(10))
      velocity = Math.max(0, 1650 + (missionTime - 60) * 20 + noise(8))
      acceleration = 30 - (missionTime - 60) * 0.1 + noise(1.5)
      pitch = 45 - (missionTime - 60) * 0.3
      yaw = Math.sin(missionTime * 0.03) * 2 + noise(0.3)
      roll = Math.sin(missionTime * 0.05) * 3 + noise(0.5)
      verticalVelocity = velocity * Math.cos((90 - pitch) * Math.PI / 180)
      break
    case 'MECO':
      altitude = Math.max(0, 28100 + (missionTime - 120) * 250 + noise(15))
      velocity = Math.max(0, 2850 + (missionTime - 120) * 10 + noise(10))
      acceleration = 20 - (missionTime - 120) * 0.2 + noise(1)
      pitch = 27 - (missionTime - 120) * 0.2
      yaw = Math.sin(missionTime * 0.02) * 1.5 + noise(0.3)
      roll = Math.sin(missionTime * 0.03) * 2 + noise(0.4)
      verticalVelocity = velocity * Math.cos((90 - pitch) * Math.PI / 180)
      break
    case 'Coast':
      altitude = Math.max(0, 43100 + (missionTime - 180) * 100 + noise(20))
      velocity = Math.max(0, 3450 - (missionTime - 180) * 2 + noise(12))
      acceleration = noise(0.3)
      pitch = 15 - (missionTime - 180) * 0.1
      yaw = Math.sin(missionTime * 0.01) * 1 + noise(0.2)
      roll = Math.sin(missionTime * 0.02) * 1 + noise(0.2)
      verticalVelocity = velocity * Math.cos((90 - pitch) * Math.PI / 180)
      break
    case 'Descent':
      altitude = Math.max(0, 49100 - (missionTime - 240) * 150 + noise(25))
      velocity = Math.max(0, 3330 - (missionTime - 240) * 10 + noise(15))
      acceleration = -5 + noise(0.5)
      pitch = 3 + Math.sin(missionTime * 0.05) * 2
      yaw = Math.sin(missionTime * 0.02) * 2 + noise(0.4)
      roll = Math.sin(missionTime * 0.03) * 3 + noise(0.5)
      verticalVelocity = -150 + noise(5)
      break
  }
  
  // Calculate position based on trajectory
  const distance = missionTime * 0.5 // km from launch site
  const bearing = 85 * (Math.PI / 180) // Heading east-southeast
  const latOffset = (distance / 111) * Math.cos(bearing)
  const lngOffset = (distance / (111 * Math.cos(LAUNCH_LAT * Math.PI / 180))) * Math.sin(bearing)
  
  // Environmental data with proper bounds
  const altitudeKm = Math.max(0, altitude) / 1000
  const tempAtAltitude = Math.max(-80, Math.min(50, 15 - altitudeKm * 6.5 + noise(1)))
  
  // Pressure calculation with safe bounds to prevent NaN
  const pressureRatio = Math.max(0, Math.min(1, 1 - (altitude / 44330)))
  const pressureAtAltitude = Math.max(0.001, 101.325 * Math.pow(pressureRatio, 5.255))
  
  return {
    missionTime,
    altitude: Math.max(0, altitude),
    velocity: Math.max(0, velocity),
    acceleration,
    pitch: Math.max(-90, Math.min(90, pitch)),
    yaw,
    roll,
    temperature: tempAtAltitude,
    pressure: pressureAtAltitude,
    latitude: LAUNCH_LAT + latOffset,
    longitude: LAUNCH_LNG + lngOffset,
    satellites: 12 + Math.floor(Math.abs(smoothNoise(missionTime, 4))),
    signalStrength: Math.max(20, Math.min(100, 85 - (altitude / 1000) * 0.5 + noise(2))),
    batteryLevel: Math.max(10, Math.min(100, 95 - missionTime * 0.1 + noise(0.5))),
    maxQ: altitude > 10000 && altitude < 15000 ? velocity * 0.5 : 0,
    mach: Math.max(0, velocity / 343),
    verticalVelocity,
  }
}

export function useTelemetry(updateInterval = 100) {
  const [telemetry, setTelemetry] = useState<TelemetryData | null>(null)
  const [phase, setPhase] = useState<string>('Ignition')
  const [history, setHistory] = useState<HistoricalData[]>([])
  const [flightPath, setFlightPath] = useState<[number, number][]>([[LAUNCH_LAT, LAUNCH_LNG]])
  const [isConnected, setIsConnected] = useState(true)
  const [missionTime, setMissionTime] = useState(0)
  const [isRunning, setIsRunning] = useState(true)
  const lastHistoryTime = useRef(-1)

  const resetMission = useCallback(() => {
    setMissionTime(0)
    setHistory([])
    setFlightPath([[LAUNCH_LAT, LAUNCH_LNG]])
    setIsRunning(true)
    lastHistoryTime.current = -1
  }, [])

  const togglePause = useCallback(() => {
    setIsRunning(prev => !prev)
  }, [])

  useEffect(() => {
    if (!isRunning) return

    const interval = setInterval(() => {
      setMissionTime(prev => {
        const newTime = prev + updateInterval / 1000
        
        const data = generateTelemetry(newTime)
        const fullData: TelemetryData = {
          ...data,
          timestamp: Date.now(),
        }
        
        setTelemetry(fullData)
        setPhase(getFlightPhase(newTime))
        
        // Update history every second (not on every tick)
        const currentSecond = Math.floor(newTime)
        if (currentSecond > lastHistoryTime.current) {
          lastHistoryTime.current = currentSecond
          
          setHistory(h => {
            const newHistory = [...h, {
              time: currentSecond,
              altitude: data.altitude,
              velocity: data.velocity,
              acceleration: data.acceleration,
            }]
            // Keep last 5 minutes of data
            return newHistory.slice(-300)
          })
          
          setFlightPath(fp => {
            const newPath = [...fp, [data.latitude, data.longitude] as [number, number]]
            return newPath.slice(-600)
          })
        }
        
        // Simulate rare connection issues
        if (Math.random() < 0.0005) {
          setIsConnected(false)
          setTimeout(() => setIsConnected(true), 500)
        }
        
        return newTime
      })
    }, updateInterval)

    return () => clearInterval(interval)
  }, [updateInterval, isRunning])

  return {
    telemetry,
    phase, 
    history,
    flightPath,
    isConnected,
    missionTime,
    isRunning,
    resetMission,
    togglePause,
    launchPosition: [LAUNCH_LAT, LAUNCH_LNG] as [number, number],
  }
}
