"use client"

import { useMemo, useState, type ReactNode } from 'react'
import {
  AlertTriangle,
  CheckCircle2,
  Lock,
  Power,
  RotateCcw,
  Send,
  Terminal,
  ToggleLeft,
  ToggleRight,
  Unlock,
} from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'

type CommandType =
  | 'VALVE_COMMAND'
  | 'SWITCH_STATE_COMMAND'
  | 'SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND'
  | 'EMPTY_COMMAND'
  | 'RAW_COMMAND'

type Valve =
  | 'TANK_DEPRESS_VENT_VALVE'
  | 'ENGINE_VALVE'
  | 'LOADING_VALVE'
  | 'LOADING_LINE_DEPRESS_VENT_VALVE'

type LCState =
  | 'STANDBY'
  | 'STANDBY_PRESSURE_WARNING'
  | 'STANDBY_PRESSURE_WARNING_EXTERNAL_VENT'
  | 'LOADING'
  | 'PRE_FLIGHT_CHECK'
  | 'PRE_LAUNCH_WIND_CHECK'
  | 'PRE_LAUNCH_UMBRILICAL_DISCONNECT'
  | 'IGNITION_OPEN_VALVE'
  | 'IGNITION_IGNITERS_ON'
  | 'IGNITION_IGNITERS_OFF'
  | 'ABORT'

type CommandPayload = {
  command_type: CommandType
  uint_value?: number
  valve?: Valve
  state?: LCState
  bool_value?: boolean
  string_value?: string
}

type CommandResult = {
  ok: boolean
  title: string
  detail: string
}

type TelemetryMode = 'live' | 'simulated'

const DEFAULT_API_URL = 'http://localhost:8080'

const valveOptions: Array<{ value: Valve; label: string }> = [
  { value: 'TANK_DEPRESS_VENT_VALVE', label: 'Tank Depress Vent' },
  { value: 'ENGINE_VALVE', label: 'Engine Valve' },
  { value: 'LOADING_VALVE', label: 'Loading Valve' },
  { value: 'LOADING_LINE_DEPRESS_VENT_VALVE', label: 'Loading Line Depress' },
]

const stateOptions: Array<{ value: LCState; label: string }> = [
  { value: 'STANDBY', label: 'Standby' },
  { value: 'STANDBY_PRESSURE_WARNING', label: 'Standby Pressure Warning' },
  { value: 'STANDBY_PRESSURE_WARNING_EXTERNAL_VENT', label: 'Standby Pressure External Vent' },
  { value: 'LOADING', label: 'Loading' },
  { value: 'PRE_FLIGHT_CHECK', label: 'Pre Flight Check' },
  { value: 'PRE_LAUNCH_WIND_CHECK', label: 'Pre Launch Wind Check' },
  { value: 'PRE_LAUNCH_UMBRILICAL_DISCONNECT', label: 'Pre Launch Umbilical Disconnect' },
  { value: 'IGNITION_OPEN_VALVE', label: 'Ignition Open Valve' },
  { value: 'IGNITION_IGNITERS_ON', label: 'Ignition Igniters On' },
  { value: 'IGNITION_IGNITERS_OFF', label: 'Ignition Igniters Off' },
  { value: 'ABORT', label: 'Abort' },
]

function getTelemetryApiUrl() {
  return (process.env.NEXT_PUBLIC_TELEMETRY_API_URL || DEFAULT_API_URL).replace(/\/+$/, '')
}

function getTelemetryMode(): TelemetryMode {
  const mode = process.env.NEXT_PUBLIC_TELEMETRY_MODE?.toLowerCase()
  return mode === 'simulated' || mode === 'simulation' || mode === 'mock' ? 'simulated' : 'live'
}

async function readResponse(response: Response) {
  const contentType = response.headers.get('content-type') || ''
  if (contentType.includes('application/json')) {
    return response.json()
  }
  return response.text()
}

function responseDetail(body: unknown) {
  if (typeof body === 'string') return body
  if (typeof body === 'object' && body !== null) {
    if ('error' in body && typeof body.error === 'string') return body.error
    if ('raw_message' in body && typeof body.raw_message === 'string') return `Sent ${body.raw_message || 'empty payload'}`
    if ('message' in body && typeof body.message === 'string') return body.message
  }
  return 'Command accepted'
}

function simulatedCommandDetail(payload: CommandPayload) {
  switch (payload.command_type) {
    case 'VALVE_COMMAND':
      return `Simulated TX: ${payload.valve} -> ${payload.uint_value === 1 ? 'open' : 'close'}`
    case 'SWITCH_STATE_COMMAND':
      return `Simulated TX: switch state -> ${payload.state}`
    case 'SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND':
      return `Simulated TX: external vent default -> ${payload.bool_value ? 'enabled' : 'disabled'}`
    case 'RAW_COMMAND':
      return `Simulated TX: ${payload.string_value}`
    case 'EMPTY_COMMAND':
      return 'Simulated TX: empty command'
    default:
      return 'Simulated TX: command accepted locally'
  }
}

function CommandSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="rounded-md border border-border bg-secondary/20 p-3">
      <div className="mb-3 text-xs font-semibold uppercase tracking-wider text-primary">{title}</div>
      {children}
    </div>
  )
}

interface CommandDialogProps {
  className?: string
  compact?: boolean
}

export function CommandDialog({ className, compact = false }: CommandDialogProps) {
  const apiUrl = useMemo(() => getTelemetryApiUrl(), [])
  const isSimulated = useMemo(() => getTelemetryMode() === 'simulated', [])
  const commandTarget = isSimulated ? 'Simulated command TX (no backend request)' : `${apiUrl}/command`
  const [selectedValve, setSelectedValve] = useState<Valve>('ENGINE_VALVE')
  const [selectedState, setSelectedState] = useState<LCState>('STANDBY')
  const [rawCommand, setRawCommand] = useState('SSSTBY|')
  const [isSending, setIsSending] = useState(false)
  const [result, setResult] = useState<CommandResult | null>(null)

  const sendCommand = async (payload: CommandPayload, title: string) => {
    setIsSending(true)
    setResult(null)

    if (isSimulated) {
      setResult({
        ok: true,
        title: `${title} (simulated)`,
        detail: simulatedCommandDetail(payload),
      })
      setIsSending(false)
      return
    }

    try {
      const response = await fetch(`${apiUrl}/command`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      })
      const body = await readResponse(response)

      if (!response.ok) {
        throw new Error(responseDetail(body))
      }

      setResult({
        ok: true,
        title,
        detail: responseDetail(body),
      })
    } catch (error) {
      setResult({
        ok: false,
        title: 'Command failed',
        detail: error instanceof Error ? error.message : 'Unknown command error',
      })
    } finally {
      setIsSending(false)
    }
  }

  const sendValveCommand = (value: 0 | 1) => {
    sendCommand(
      {
        command_type: 'VALVE_COMMAND',
        valve: selectedValve,
        uint_value: value,
      },
      `${value === 1 ? 'Opened' : 'Closed'} ${valveOptions.find(option => option.value === selectedValve)?.label}`,
    )
  }

  const sendStateCommand = () => {
    sendCommand(
      {
        command_type: 'SWITCH_STATE_COMMAND',
        state: selectedState,
      },
      `State command sent`,
    )
  }

  const sendExternalVentCommand = (value: boolean) => {
    sendCommand(
      {
        command_type: 'SET_EXTERNAL_VENT_AS_DEFAULT_COMMAND',
        bool_value: value,
      },
      `External vent default ${value ? 'enabled' : 'disabled'}`,
    )
  }

  const sendRawCommand = () => {
    sendCommand(
      {
        command_type: 'RAW_COMMAND',
        string_value: rawCommand,
      },
      'Raw command sent',
    )
  }

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button
          variant="outline"
          size={compact ? 'icon' : 'sm'}
          className={className}
          title="Commands"
          aria-label="Commands"
        >
          <Terminal className="w-4 h-4" />
          {!compact && 'Commands'}
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-2xl z-50">
        <DialogHeader>
          <DialogTitle>Command Console</DialogTitle>
          <DialogDescription>{commandTarget}</DialogDescription>
        </DialogHeader>

        <Tabs defaultValue="quick" className="gap-4">
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="quick" className="data-[state=active]:bg-primary! data-[state=active]:text-primary-foreground!">
              <Power className="w-4 h-4" />
              Quick
            </TabsTrigger>
            <TabsTrigger value="raw" className="data-[state=active]:bg-primary! data-[state=active]:text-primary-foreground!">
              <Terminal className="w-4 h-4" />
              Raw
            </TabsTrigger>
          </TabsList>

          <TabsContent value="quick" className="space-y-3">
            <CommandSection title="Valve Control">
              <div className="grid gap-2 sm:grid-cols-[1fr_auto_auto]">
                <Select value={selectedValve} onValueChange={value => setSelectedValve(value as Valve)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {valveOptions.map(option => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button variant="outline" className="hover:text-white" onClick={() => sendValveCommand(0)} disabled={isSending}>
                  <Lock className="w-4 h-4" />
                  Close
                </Button>
                <Button onClick={() => sendValveCommand(1)} disabled={isSending}>
                  <Unlock className="w-4 h-4" />
                  Open
                </Button>
              </div>
            </CommandSection>

            <CommandSection title="Launch Control State">
              <div className="grid gap-2 sm:grid-cols-[1fr_auto]">
                <Select value={selectedState} onValueChange={value => setSelectedState(value as LCState)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {stateOptions.map(option => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button onClick={sendStateCommand} disabled={isSending}>
                  <Send className="w-4 h-4" />
                  Send
                </Button>
              </div>
            </CommandSection>

            <CommandSection title="External Vent Default">
              <div className="grid gap-2 sm:grid-cols-2">
                <Button className=" hover:text-white" variant="outline" onClick={() => sendExternalVentCommand(false)} disabled={isSending}>
                  <ToggleLeft className="w-4 h-4" />
                  Disable
                </Button>
                <Button  onClick={() => sendExternalVentCommand(true)} disabled={isSending}>
                  <ToggleRight className="w-4 h-4" />
                  Enable
                </Button>
              </div>
            </CommandSection>

            <Button
              variant="outline"
              className="w-full hover:text-white"
              disabled={isSending}
              onClick={() => sendCommand({ command_type: 'EMPTY_COMMAND' }, 'Empty command sent')}
            >
              <RotateCcw className="w-4 h-4" />
              Empty Command
            </Button>
          </TabsContent>

          <TabsContent value="raw" className="space-y-3">
            <div className="grid gap-2">
              <Input
                value={rawCommand}
                onChange={event => setRawCommand(event.target.value)}
                placeholder="SSSTBY|"
                disabled={isSending}
                className="font-mono"
              />
            </div>
            <Button className="w-full" onClick={sendRawCommand} disabled={isSending || rawCommand.trim() === ''}>
              <Send className="w-4 h-4" />
              Send Raw
            </Button>
          </TabsContent>
        </Tabs>

        {result && (
          <Alert variant={result.ok ? 'default' : 'destructive'}>
            {result.ok ? <CheckCircle2 className="h-4 w-4" /> : <AlertTriangle className="h-4 w-4" />}
            <AlertTitle>{result.title}</AlertTitle>
            <AlertDescription>{result.detail}</AlertDescription>
          </Alert>
        )}
      </DialogContent>
    </Dialog>
  )
}
