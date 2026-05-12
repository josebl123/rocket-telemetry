"use client"

import { useState, useEffect, useCallback, useRef } from 'react'

export interface TelemetryData {
  timestamp: number
  receivedAt: string
  connectionStatus: string
  missionTime: number
  missionTimeHMMSS: number
  packetNumber: number
  fsmState: number
  altitude: number
  velocity: number
  acceleration: number
  adxlY: number
  iimY: number
  pitch: number
  yaw: number
  roll: number
  temperature: number
  pressure: number
  pressureHpa: number
  latitude: number
  longitude: number
  gnssAltitude: number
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

type BackendTelemetry = Record<string, unknown>
type TelemetryMode = 'live' | 'simulated'

const DEFAULT_API_URL = 'http://localhost:8080'
const RECONNECT_DELAY_MS = 1000
const COMMANDS_CAPABILITY_POLL_MS = 5000
const SIMULATED_UPDATE_INTERVAL_MS = 100
const SIMULATED_LAUNCH_LAT = 28.5729
const SIMULATED_LAUNCH_LNG = -80.6490

function getTelemetryApiUrl() {
  return trimTrailingSlash(process.env.NEXT_PUBLIC_TELEMETRY_API_URL || DEFAULT_API_URL)
}

function getTelemetryMode(): TelemetryMode {
  const mode = process.env.NEXT_PUBLIC_TELEMETRY_MODE?.toLowerCase()
  return mode === 'simulated' || mode === 'simulation' || mode === 'mock' ? 'simulated' : 'live'
}

function getSimulatedCommandsEnabled() {
  const value = process.env.NEXT_PUBLIC_COMMANDS_ENABLED?.trim().toLowerCase()
  return value === '1' || value === 'true' || value === 'yes' || value === 'on'
}

function getTelemetryWebSocketUrl() {
  const explicitUrl = process.env.NEXT_PUBLIC_TELEMETRY_WS_URL
  if (explicitUrl) return explicitUrl

  try {
    const apiUrl = new URL(getTelemetryApiUrl())
    apiUrl.protocol = apiUrl.protocol === 'https:' ? 'wss:' : 'ws:'
    apiUrl.pathname = '/telemetry'
    apiUrl.search = ''
    apiUrl.hash = ''
    return apiUrl.toString()
  } catch {
    return 'ws://localhost:8080/telemetry'
  }
}

function trimTrailingSlash(value: string) {
  return value.replace(/\/+$/, '')
}

function isRecord(value: unknown): value is BackendTelemetry {
  return typeof value === 'object' && value !== null
}

function readNumber(record: BackendTelemetry, key: string): number | null {
  const value = record[key]
  if (typeof value === 'number' && Number.isFinite(value)) return value
  if (typeof value === 'string' && value.trim() !== '') {
    const parsed = Number(value)
    return Number.isFinite(parsed) ? parsed : null
  }
  return null
}

function readString(record: BackendTelemetry, key: string): string | null {
  const value = record[key]
  return typeof value === 'string' ? value : null
}

function readBoolean(record: BackendTelemetry, key: string): boolean | null {
  const value = record[key]
  if (typeof value === 'boolean') return value
  if (typeof value === 'string') {
    const normalized = value.trim().toLowerCase()
    if (normalized === 'true' || normalized === '1' || normalized === 'yes' || normalized === 'on') return true
    if (normalized === 'false' || normalized === '0' || normalized === 'no' || normalized === 'off') return false
  }
  return null
}

function getSimulatedFlightPhase(missionTime: number): string {
  if (missionTime < 5) return 'Standby'
  if (missionTime < 10) return 'Ignition'
  if (missionTime < 45) return 'Ascent'
  if (missionTime < 75) return 'Coast'
  if (missionTime < 120) return 'Descent'
  return 'Landed'
}

function getSimulatedFSMState(phase: string): number {
  switch (phase) {
    case 'Standby': return 0
    case 'Ignition': return 1
    case 'Ascent': return 2
    case 'Coast': return 3
    case 'Descent': return 4
    case 'Landed': return 5
    default: return 0
  }
}

function smoothNoise(seed: number, amplitude = 1): number {
  return Math.sin(seed * 0.1) * amplitude * 0.5
    + Math.sin(seed * 0.23) * amplitude * 0.3
    + Math.sin(seed * 0.47) * amplitude * 0.2
}

function missionTimeToHMMSS(missionTime: number): number {
  const totalSeconds = Math.max(0, Math.floor(missionTime))
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60
  return hours * 10000 + minutes * 100 + seconds
}

function generateSimulatedTelemetryPayload(missionTime: number, packetNumber: number): BackendTelemetry {
  const phase = getSimulatedFlightPhase(missionTime)
  const noise = (amplitude = 1) => smoothNoise(missionTime * 10, amplitude)

  let altitude = 0
  let velocity = 0
  let accelerationMS2 = 0
  let pitch = 90
  let roll = 0

  switch (phase) {
    case 'Standby':
      altitude = Math.max(0, noise(0.2))
      velocity = Math.max(0, noise(0.1))
      accelerationMS2 = noise(0.05)
      pitch = 90 + noise(0.2)
      roll = noise(0.3)
      break
    case 'Ignition':
      altitude = Math.max(0, (missionTime - 5) * 8 + noise(1))
      velocity = Math.max(0, (missionTime - 5) * 16 + noise(2))
      accelerationMS2 = 18 + noise(1.5)
      pitch = 90 - (missionTime - 5) * 0.8 + noise(0.3)
      roll = noise(2)
      break
    case 'Ascent':
      altitude = Math.max(0, 40 + (missionTime - 10) * 95 + noise(8))
      velocity = Math.max(0, 80 + (missionTime - 10) * 7 + noise(4))
      accelerationMS2 = 24 - (missionTime - 10) * 0.12 + noise(1.2)
      pitch = 86 - (missionTime - 10) * 1.1 + noise(0.6)
      roll = Math.sin(missionTime * 0.35) * 12 + noise(1)
      break
    case 'Coast':
      altitude = Math.max(0, 3365 + (missionTime - 45) * 35 + noise(12))
      velocity = Math.max(0, 325 - (missionTime - 45) * 4.2 + noise(5))
      accelerationMS2 = -1.5 + noise(0.4)
      pitch = 48 - (missionTime - 45) * 0.7 + noise(0.8)
      roll = Math.sin(missionTime * 0.25) * 9 + noise(0.8)
      break
    case 'Descent':
      altitude = Math.max(0, 4415 - (missionTime - 75) * 88 + noise(14))
      velocity = Math.max(0, 190 - (missionTime - 75) * 2.8 + noise(5))
      accelerationMS2 = -6 + noise(0.8)
      pitch = Math.max(0, 27 - (missionTime - 75) * 0.4 + noise(0.8))
      roll = Math.sin(missionTime * 0.3) * 15 + noise(1.2)
      break
    default:
      altitude = Math.max(0, noise(0.3))
      velocity = Math.max(0, noise(0.2))
      accelerationMS2 = noise(0.08)
      pitch = 0 + noise(0.5)
      roll = noise(1)
      break
  }

  const distanceKm = Math.min(10, missionTime * 0.08)
  const bearing = 82 * (Math.PI / 180)
  const latOffset = (distanceKm / 111) * Math.cos(bearing)
  const lngOffset = (distanceKm / (111 * Math.cos(SIMULATED_LAUNCH_LAT * Math.PI / 180))) * Math.sin(bearing)
  const pressureKpa = Math.max(35, 101.325 * Math.pow(Math.max(0, 1 - altitude / 44330), 5.255))
  const temperature = Math.max(-25, Math.min(35, 24 - (altitude / 1000) * 5.2 + noise(0.8)))

  return {
    received_at: new Date().toISOString(),
    connection_status: 'OK',
    mission_time_hmmss: missionTimeToHMMSS(missionTime),
    mission_time_seconds: missionTime,
    packet_number: packetNumber,
    fsm_state: getSimulatedFSMState(phase),
    battery_percent: Math.max(35, Math.round(96 - missionTime * 0.12 + noise(0.5))),
    adxl_y: Math.round(accelerationMS2 * 60),
    iim_y: Math.round(Math.sin(missionTime * 0.7) * 180 + noise(12)),
    roll_degrees: roll,
    pitch_degrees: pitch,
    velocity_m_s: velocity,
    baro_altitude_m: altitude,
    gnss_latitude: SIMULATED_LAUNCH_LAT + latOffset,
    gnss_longitude: SIMULATED_LAUNCH_LNG + lngOffset,
    gnss_altitude_m: Math.round(altitude + noise(3)),
    satellites: Math.max(0, 10 + Math.floor(Math.abs(noise(4)))),
    pressure_kpa: pressureKpa,
    pressure_hpa: Math.round(pressureKpa * 10),
    temperature_celsius: Math.round(temperature),
  }
}

function normalizeTelemetryPayload(payload: unknown, previous: TelemetryData | null): TelemetryData | null {
  if (!isRecord(payload)) return null

  const receivedAt = readString(payload, 'received_at') || new Date().toISOString()
  const timestamp = Date.parse(receivedAt)
  const missionTime = readNumber(payload, 'mission_time_seconds')
  const missionTimeHMMSS = readNumber(payload, 'mission_time_hmmss')
  const packetNumber = readNumber(payload, 'packet_number')
  const fsmState = readNumber(payload, 'fsm_state')
  const batteryLevel = readNumber(payload, 'battery_percent')
  const adxlY = readNumber(payload, 'adxl_y')
  const iimY = readNumber(payload, 'iim_y') ?? readNumber(payload, 'im_y')
  const roll = readNumber(payload, 'roll_degrees')
  const pitch = readNumber(payload, 'pitch_degrees')
  const velocity = readNumber(payload, 'velocity_m_s')
  const altitude = readNumber(payload, 'baro_altitude_m')
  const latitude = readNumber(payload, 'gnss_latitude')
  const longitude = readNumber(payload, 'gnss_longitude')
  const gnssAltitude = readNumber(payload, 'gnss_altitude_m')
  const satellites = readNumber(payload, 'satellites')
  const pressure = readNumber(payload, 'pressure_kpa')
  const pressureHpa = readNumber(payload, 'pressure_hpa')
  const temperature = readNumber(payload, 'temperature_celsius')

  if (
    missionTime === null ||
    missionTimeHMMSS === null ||
    packetNumber === null ||
    fsmState === null ||
    batteryLevel === null ||
    adxlY === null ||
    iimY === null ||
    roll === null ||
    pitch === null ||
    velocity === null ||
    altitude === null ||
    latitude === null ||
    longitude === null ||
    gnssAltitude === null ||
    satellites === null ||
    pressure === null ||
    pressureHpa === null ||
    temperature === null
  ) {
    return null
  }

  const elapsedSeconds = previous ? missionTime - previous.missionTime : 0
  const verticalVelocity = previous && elapsedSeconds > 0
    ? (altitude - previous.altitude) / elapsedSeconds
    : previous?.verticalVelocity || 0
  const connectionStatus = readString(payload, 'connection_status') || 'OK'
  const telemetryFresh = connectionStatus === 'OK'

  return {
    timestamp: Number.isFinite(timestamp) ? timestamp : Date.now(),
    receivedAt,
    connectionStatus,
    missionTime,
    missionTimeHMMSS,
    packetNumber,
    fsmState,
    altitude,
    velocity,
    acceleration: adxlY,
    adxlY,
    iimY,
    pitch,
    yaw: 0,
    roll,
    temperature,
    pressure,
    pressureHpa,
    latitude,
    longitude,
    gnssAltitude,
    satellites,
    signalStrength: telemetryFresh ? 100 : 0,
    batteryLevel,
    maxQ: 0,
    mach: Math.max(0, velocity / 343),
    verticalVelocity,
  }
}

function getPhaseLabel(telemetry: TelemetryData | null, connected: boolean) {
  if (!connected) return 'Disconnected'
  if (!telemetry) return 'Waiting'
  if (telemetry.connectionStatus !== 'OK') return 'Stale'
  return `FSM ${telemetry.fsmState}`
}

export function useTelemetry() {
  const telemetryMode = getTelemetryMode()
  const isSimulated = telemetryMode === 'simulated'
  const [telemetry, setTelemetry] = useState<TelemetryData | null>(null)
  const [phase, setPhase] = useState<string>('Waiting')
  const [history, setHistory] = useState<HistoricalData[]>([])
  const [flightPath, setFlightPath] = useState<[number, number][]>([])
  const [launchPosition, setLaunchPosition] = useState<[number, number] | null>(null)
  const [isConnected, setIsConnected] = useState(false)
  const [isRunning, setIsRunning] = useState(true)
  const [commandsEnabled, setCommandsEnabled] = useState(() => isSimulated ? getSimulatedCommandsEnabled() : false)
  const lastHistoryTime = useRef(-1)
  const telemetryRef = useRef<TelemetryData | null>(null)
  const isRunningRef = useRef(true)
  const simulatedMissionTimeRef = useRef(0)
  const simulatedPacketRef = useRef(0)

  const processTelemetry = useCallback((payload: unknown) => {
    if (!isRunningRef.current) return

    const nextTelemetry = normalizeTelemetryPayload(payload, telemetryRef.current)
    if (!nextTelemetry) return

    telemetryRef.current = nextTelemetry
    setTelemetry(nextTelemetry)

    const telemetryFresh = nextTelemetry.connectionStatus === 'OK'
    setIsConnected(telemetryFresh)
    setPhase(getPhaseLabel(nextTelemetry, telemetryFresh))

    const position: [number, number] = [nextTelemetry.latitude, nextTelemetry.longitude]
    setLaunchPosition(current => current || position)
    setFlightPath(current => [...current, position].slice(-600))

    const currentSecond = Math.floor(nextTelemetry.missionTime)
    if (currentSecond > lastHistoryTime.current) {
      lastHistoryTime.current = currentSecond
      setHistory(current => [
        ...current,
        {
          time: currentSecond,
          altitude: nextTelemetry.altitude,
          velocity: nextTelemetry.velocity,
          acceleration: nextTelemetry.adxlY,
        },
      ].slice(-300))
    }
  }, [])

  const resetMission = useCallback(() => {
    const current = telemetryRef.current
    const currentPosition = !isSimulated && current ? [current.latitude, current.longitude] as [number, number] : null

    if (isSimulated) {
      simulatedMissionTimeRef.current = 0
      simulatedPacketRef.current = 0
      telemetryRef.current = null
      setTelemetry(null)
      setPhase('Simulated')
      setIsConnected(true)
    }

    lastHistoryTime.current = -1
    setHistory([])
    setFlightPath(currentPosition ? [currentPosition] : [])
    setLaunchPosition(currentPosition)
    setIsRunning(true)
    isRunningRef.current = true
  }, [isSimulated])

  const togglePause = useCallback(() => {
    setIsRunning(current => {
      const next = !current
      isRunningRef.current = next
      return next
    })
  }, [])

  useEffect(() => {
    isRunningRef.current = isRunning
  }, [isRunning])

  useEffect(() => {
    if (isSimulated) {
      setCommandsEnabled(getSimulatedCommandsEnabled())
      return
    }

    let cancelled = false

    const loadCommandsCapability = async () => {
      try {
        const response = await fetch(`${getTelemetryApiUrl()}/healthz`, { cache: 'no-store' })
        if (!response.ok) throw new Error('health request failed')

        const payload = await response.json()
        const enabled = isRecord(payload) ? readBoolean(payload, 'commands_enabled') : null
        if (!cancelled) setCommandsEnabled(enabled === true)
      } catch {
        if (!cancelled) setCommandsEnabled(false)
      }
    }

    loadCommandsCapability()
    const interval = setInterval(loadCommandsCapability, COMMANDS_CAPABILITY_POLL_MS)

    return () => {
      cancelled = true
      clearInterval(interval)
    }
  }, [isSimulated])

  useEffect(() => {
    if (isSimulated) return

    const controller = new AbortController()

    fetch(`${getTelemetryApiUrl()}/telemetry/latest`, { signal: controller.signal })
      .then(response => response.ok ? response.json() : null)
      .then(payload => {
        if (payload) processTelemetry(payload)
      })
      .catch(() => {
        setIsConnected(false)
        setPhase(getPhaseLabel(telemetryRef.current, false))
      })

    return () => controller.abort()
  }, [isSimulated, processTelemetry])

  useEffect(() => {
    if (isSimulated) return

    let socket: WebSocket | null = null
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null
    let closedByEffect = false

    const connect = () => {
      socket = new WebSocket(getTelemetryWebSocketUrl())

      socket.onopen = () => {
        setIsConnected(true)
        setPhase(getPhaseLabel(telemetryRef.current, true))
      }

      socket.onmessage = event => {
        try {
          processTelemetry(JSON.parse(event.data))
        } catch {
          // Ignore malformed browser-side messages; backend health exposes parser errors.
        }
      }

      socket.onclose = () => {
        setIsConnected(false)
        setPhase(getPhaseLabel(telemetryRef.current, false))

        if (!closedByEffect) {
          reconnectTimer = setTimeout(connect, RECONNECT_DELAY_MS)
        }
      }

      socket.onerror = () => {
        socket?.close()
      }
    }

    connect()

    return () => {
      closedByEffect = true
      if (reconnectTimer) clearTimeout(reconnectTimer)
      socket?.close()
    }
  }, [isSimulated, processTelemetry])

  useEffect(() => {
    if (!isSimulated) return

    setIsConnected(true)
    setPhase('Simulated')

    const interval = setInterval(() => {
      if (!isRunningRef.current) return

      simulatedMissionTimeRef.current += SIMULATED_UPDATE_INTERVAL_MS / 1000
      simulatedPacketRef.current += 1

      const missionTime = simulatedMissionTimeRef.current
      const simulatedPhase = getSimulatedFlightPhase(missionTime)

      processTelemetry(generateSimulatedTelemetryPayload(missionTime, simulatedPacketRef.current))
      setPhase(`SIM ${simulatedPhase}`)
    }, SIMULATED_UPDATE_INTERVAL_MS)

    return () => clearInterval(interval)
  }, [isSimulated, processTelemetry])

  return {
    telemetry,
    phase,
    history,
    flightPath,
    isConnected,
    missionTime: telemetry?.missionTime || 0,
    isRunning,
    commandsEnabled,
    resetMission,
    togglePause,
    launchPosition: launchPosition || ([telemetry?.latitude || 0, telemetry?.longitude || 0] as [number, number]),
  }
}
