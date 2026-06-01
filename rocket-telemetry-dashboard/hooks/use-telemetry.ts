"use client"

import { useState, useEffect, useCallback, useRef } from 'react'

export interface TelemetryData {
  timestamp: number
  timestampUS: number
  receivedAt: string
  connectionStatus: string
  missionTime: number
  frameNumber: number
  packetNumber: number
  altitude: number
  baroAltitude: number
  velocity: number
  acceleration: number
  adxlMagnitude: number
  adxlX: number
  adxlY: number
  adxlZ: number
  imuAccelX: number
  imuAccelY: number
  imuAccelZ: number
  imuGyroX: number
  imuGyroY: number
  imuGyroZ: number
  pitch: number
  yaw: number
  roll: number
  temperature: number
  pressure: number
  pressureHpa: number
  latitude: number
  longitude: number
  gnssAltitude: number
  gnssFixType: number
  gnssHorizontalAccuracy: number
  gnssVerticalAccuracy: number
  satellites: number
  signalStrength: number
  batteryVoltage: number
  batteryMv: number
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
const INITIAL_PITCH_DEGREES = 90
const MAX_VISUAL_PITCH_DELTA_DEGREES = 18
const MAX_VISUAL_ROLL_DEGREES = 28
const ATTITUDE_RETURN_RATE = 1.8
const CSV_REPLAY_COMPLETE_STATUS = 'CSV_REPLAY_COMPLETE'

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

function requiredNumber(record: BackendTelemetry, ...keys: string[]) {
  for (const key of keys) {
    const value = readNumber(record, key)
    if (value !== null) return value
  }
  return null
}

function clamp(value: number, min: number, max: number) {
  return Math.min(max, Math.max(min, value))
}

function wrapDegrees(value: number) {
  let wrapped = value
  while (wrapped > 180) wrapped -= 360
  while (wrapped < -180) wrapped += 360
  return wrapped
}

function vectorMagnitude(x: number, y: number, z: number) {
  return Math.sqrt(x * x + y * y + z * z)
}

function dampToward(value: number, target: number, deltaSeconds: number) {
  const factor = clamp(deltaSeconds * ATTITUDE_RETURN_RATE, 0, 0.2)
  return value + (target - value) * factor
}

function fixTypeLabel(fixType: number) {
  switch (fixType) {
    case 0: return 'No Fix'
    case 1: return 'Dead Reckoning'
    case 2: return '2D Fix'
    case 3: return '3D Fix'
    case 4: return 'GNSS + DR'
    case 5: return 'Time Only'
    default: return `Fix ${fixType}`
  }
}

function getSimulatedFlightPhase(missionTime: number): string {
  if (missionTime < 5) return 'Standby'
  if (missionTime < 10) return 'Ignition'
  if (missionTime < 45) return 'Ascent'
  if (missionTime < 75) return 'Coast'
  if (missionTime < 120) return 'Descent'
  return 'Landed'
}

function smoothNoise(seed: number, amplitude = 1): number {
  return Math.sin(seed * 0.1) * amplitude * 0.5
    + Math.sin(seed * 0.23) * amplitude * 0.3
    + Math.sin(seed * 0.47) * amplitude * 0.2
}

function generateSimulatedTelemetryPayload(missionTime: number, frameNumber: number): BackendTelemetry {
  const phase = getSimulatedFlightPhase(missionTime)
  const noise = (amplitude = 1) => smoothNoise(missionTime * 10, amplitude)

  let altitude = 0
  let velocity = 0
  let accelerationMS2 = 0
  let gyroX = noise(0.15)
  let gyroY = noise(0.3)

  switch (phase) {
    case 'Standby':
      altitude = Math.max(0, noise(0.2))
      velocity = Math.max(0, noise(0.1))
      accelerationMS2 = noise(0.05)
      gyroX = noise(0.12)
      gyroY = noise(0.18)
      break
    case 'Ignition':
      altitude = Math.max(0, (missionTime - 5) * 8 + noise(1))
      velocity = Math.max(0, (missionTime - 5) * 16 + noise(2))
      accelerationMS2 = 18 + noise(1.5)
      gyroX = -0.25 + noise(0.2)
      gyroY = 1.4 + noise(0.8)
      break
    case 'Ascent':
      altitude = Math.max(0, 40 + (missionTime - 10) * 95 + noise(8))
      velocity = Math.max(0, 80 + (missionTime - 10) * 7 + noise(4))
      accelerationMS2 = 24 - (missionTime - 10) * 0.12 + noise(1.2)
      gyroX = -0.2 + noise(0.35)
      gyroY = Math.sin(missionTime * 0.35) * 1.8 + noise(0.8)
      break
    case 'Coast':
      altitude = Math.max(0, 3365 + (missionTime - 45) * 35 + noise(12))
      velocity = Math.max(0, 325 - (missionTime - 45) * 4.2 + noise(5))
      accelerationMS2 = -1.5 + noise(0.4)
      gyroX = -0.08 + noise(0.25)
      gyroY = Math.sin(missionTime * 0.25) * 0.8 + noise(0.4)
      break
    case 'Descent':
      altitude = Math.max(0, 4415 - (missionTime - 75) * 88 + noise(14))
      velocity = Math.max(0, 190 - (missionTime - 75) * 2.8 + noise(5))
      accelerationMS2 = -6 + noise(0.8)
      gyroX = 0.18 + noise(0.3)
      gyroY = Math.sin(missionTime * 0.3) * 1.3 + noise(0.8)
      break
    default:
      altitude = Math.max(0, noise(0.3))
      velocity = Math.max(0, noise(0.2))
      accelerationMS2 = noise(0.08)
      gyroX = noise(0.12)
      gyroY = noise(0.18)
      break
  }

  const distanceKm = Math.min(10, missionTime * 0.08)
  const bearing = 82 * (Math.PI / 180)
  const latOffset = (distanceKm / 111) * Math.cos(bearing)
  const lngOffset = (distanceKm / (111 * Math.cos(SIMULATED_LAUNCH_LAT * Math.PI / 180))) * Math.sin(bearing)
  const pressureMbar = Math.max(350, 1013.25 * Math.pow(Math.max(0, 1 - altitude / 44330), 5.255))
  const temperature = Math.max(-25, Math.min(35, 24 - (altitude / 1000) * 5.2 + noise(0.8)))
  const accelYG = -(1 + accelerationMS2 / 9.80665)
  const adxlX = noise(0.08)
  const adxlY = accelYG + noise(0.15)
  const adxlZ = noise(0.08)
  const hmsl = altitude + noise(3)
  const batteryMv = Math.max(6600, Math.round(8400 - missionTime * 2.5 + noise(8)))

  return {
    received_at: new Date().toISOString(),
    connection_status: 'OK',
    timestamp_us: Math.round(missionTime * 1_000_000),
    imu_timestamp_us: Math.round(missionTime * 1_000_000 - 500),
    frame_number: frameNumber,
    packet_number: frameNumber,
    mission_time_seconds: missionTime,
    imu_accel_x_g: noise(0.03),
    imu_accel_y_g: accelYG,
    imu_accel_z_g: noise(0.03),
    imu_gyro_x_dps: gyroX,
    imu_gyro_y_dps: gyroY,
    imu_gyro_z_dps: noise(1.2),
    imu_temp1_c: temperature + noise(4),
    imu_temp2_c: temperature + noise(5),
    imu_error_count: 0,
    adxl_x_g: adxlX,
    adxl_y_g: adxlY,
    adxl_z_g: adxlZ,
    adxl_magnitude_g: vectorMagnitude(adxlX, adxlY, adxlZ),
    baro_pressure_mbar: pressureMbar,
    baro_pressure_kpa: pressureMbar / 10,
    baro_temperature_c: temperature,
    baro_altitude_m: altitude,
    battery_mv: batteryMv,
    battery_v: batteryMv / 1000,
    gnss_itow_ms: Math.round(missionTime * 1000),
    gnss_latitude: SIMULATED_LAUNCH_LAT + latOffset,
    gnss_longitude: SIMULATED_LAUNCH_LNG + lngOffset,
    gnss_height_m: hmsl + 20,
    gnss_hmsl_m: hmsl,
    gnss_altitude_m: hmsl,
    gnss_ground_speed_m_s: velocity,
    gnss_h_acc_m: 0.9 + Math.abs(noise(0.2)),
    gnss_v_acc_m: 1.4 + Math.abs(noise(0.4)),
    gnss_s_acc_m_s: 0.15 + Math.abs(noise(0.05)),
    gnss_fix_type: 3,
    satellites: Math.max(0, 10 + Math.floor(Math.abs(noise(4)))),
    freshness: 1,
    crc16: 0,
    velocity_m_s: velocity,
    pressure_hpa: pressureMbar,
    pressure_kpa: pressureMbar / 10,
    temperature_celsius: temperature,
  }
}

function normalizeTelemetryPayload(payload: unknown, previous: TelemetryData | null): TelemetryData | null {
  if (!isRecord(payload)) return null

  const receivedAt = readString(payload, 'received_at') || new Date().toISOString()
  const timestamp = Date.parse(receivedAt)
  const timestampUS = requiredNumber(payload, 'timestamp_us')
  const missionTime = requiredNumber(payload, 'mission_time_seconds') ?? (timestampUS !== null ? timestampUS / 1_000_000 : null)
  const frameNumber = requiredNumber(payload, 'frame_number', 'packet_number')
  const batteryMv = requiredNumber(payload, 'battery_mv')
  const batteryVoltage = requiredNumber(payload, 'battery_v') ?? (batteryMv !== null ? batteryMv / 1000 : null)
  const adxlX = requiredNumber(payload, 'adxl_x_g')
  const adxlY = requiredNumber(payload, 'adxl_y_g', 'adxl_y')
  const adxlZ = requiredNumber(payload, 'adxl_z_g')
  const adxlMagnitude = requiredNumber(payload, 'adxl_magnitude_g') ?? (
    adxlX !== null && adxlY !== null && adxlZ !== null ? vectorMagnitude(adxlX, adxlY, adxlZ) : null
  )
  const imuAccelX = requiredNumber(payload, 'imu_accel_x_g')
  const imuAccelY = requiredNumber(payload, 'imu_accel_y_g')
  const imuAccelZ = requiredNumber(payload, 'imu_accel_z_g')
  const imuGyroX = requiredNumber(payload, 'imu_gyro_x_dps')
  const imuGyroY = requiredNumber(payload, 'imu_gyro_y_dps')
  const imuGyroZ = requiredNumber(payload, 'imu_gyro_z_dps')
  const velocity = requiredNumber(payload, 'gnss_ground_speed_m_s', 'velocity_m_s')
  const altitude = requiredNumber(payload, 'baro_altitude_m')
  const latitude = requiredNumber(payload, 'gnss_latitude')
  const longitude = requiredNumber(payload, 'gnss_longitude')
  const gnssAltitude = requiredNumber(payload, 'gnss_hmsl_m', 'gnss_altitude_m')
  const satellites = requiredNumber(payload, 'satellites')
  const pressureHpa = requiredNumber(payload, 'baro_pressure_mbar', 'pressure_hpa')
  const pressure = requiredNumber(payload, 'baro_pressure_kpa', 'pressure_kpa') ?? (pressureHpa !== null ? pressureHpa / 10 : null)
  const temperature = requiredNumber(payload, 'baro_temperature_c', 'temperature_celsius')
  const gnssFixType = requiredNumber(payload, 'gnss_fix_type') ?? 0
  const gnssHorizontalAccuracy = requiredNumber(payload, 'gnss_h_acc_m') ?? 0
  const gnssVerticalAccuracy = requiredNumber(payload, 'gnss_v_acc_m') ?? 0

  if (
    timestampUS === null ||
    missionTime === null ||
    frameNumber === null ||
    batteryMv === null ||
    batteryVoltage === null ||
    adxlX === null ||
    adxlY === null ||
    adxlZ === null ||
    adxlMagnitude === null ||
    imuAccelX === null ||
    imuAccelY === null ||
    imuAccelZ === null ||
    imuGyroX === null ||
    imuGyroY === null ||
    imuGyroZ === null ||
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
  const attitudeDeltaSeconds = previous ? clamp((timestampUS - previous.timestampUS) / 1_000_000, 0, 0.25) : 0
  const integratedPitch = (previous?.pitch ?? INITIAL_PITCH_DEGREES) + imuGyroX * attitudeDeltaSeconds
  const integratedRoll = wrapDegrees((previous?.roll ?? 0) - imuGyroY * attitudeDeltaSeconds)
  const pitch = clamp(
    dampToward(integratedPitch, INITIAL_PITCH_DEGREES, attitudeDeltaSeconds),
    INITIAL_PITCH_DEGREES - MAX_VISUAL_PITCH_DELTA_DEGREES,
    INITIAL_PITCH_DEGREES + MAX_VISUAL_PITCH_DELTA_DEGREES,
  )
  const roll = clamp(
    dampToward(integratedRoll, 0, attitudeDeltaSeconds),
    -MAX_VISUAL_ROLL_DEGREES,
    MAX_VISUAL_ROLL_DEGREES,
  )
  const connectionStatus = readString(payload, 'connection_status') || 'OK'
  const telemetryFresh = connectionStatus === 'OK' || connectionStatus === CSV_REPLAY_COMPLETE_STATUS

  return {
    timestamp: Number.isFinite(timestamp) ? timestamp : Date.now(),
    timestampUS,
    receivedAt,
    connectionStatus,
    missionTime,
    frameNumber,
    packetNumber: frameNumber,
    altitude,
    baroAltitude: altitude,
    velocity,
    acceleration: adxlMagnitude,
    adxlMagnitude,
    adxlX,
    adxlY,
    adxlZ,
    imuAccelX,
    imuAccelY,
    imuAccelZ,
    imuGyroX,
    imuGyroY,
    imuGyroZ,
    pitch,
    yaw: 0,
    roll,
    temperature,
    pressure,
    pressureHpa,
    latitude,
    longitude,
    gnssAltitude,
    gnssFixType,
    gnssHorizontalAccuracy,
    gnssVerticalAccuracy,
    satellites,
    signalStrength: telemetryFresh ? 100 : 0,
    batteryVoltage,
    batteryMv,
    maxQ: 0,
    mach: Math.max(0, velocity / 343),
    verticalVelocity,
  }
}

function getPhaseLabel(telemetry: TelemetryData | null, connected: boolean) {
  if (!connected) return 'Disconnected'
  if (!telemetry) return 'Waiting'
  if (telemetry.connectionStatus === CSV_REPLAY_COMPLETE_STATUS) return 'Replay Complete'
  if (telemetry.connectionStatus !== 'OK') return 'Stale'
  return fixTypeLabel(telemetry.gnssFixType)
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

    const telemetryFresh = nextTelemetry.connectionStatus === 'OK' || nextTelemetry.connectionStatus === CSV_REPLAY_COMPLETE_STATUS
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
          acceleration: nextTelemetry.adxlMagnitude,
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
