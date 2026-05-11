"use client"

import { useEffect, useRef, memo, useCallback } from 'react'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

interface FlightMapProps {
  currentPosition: [number, number]
  flightPath: [number, number][]
  launchPosition: [number, number]
  latitude: number
  longitude: number
}

function FlightMapComponent({ currentPosition, flightPath, launchPosition, latitude, longitude }: FlightMapProps) {
  const mapRef = useRef<L.Map | null>(null)
  const mapContainerRef = useRef<HTMLDivElement>(null)
  const pathRef = useRef<L.Polyline | null>(null)
  const markerRef = useRef<L.CircleMarker | null>(null)
  const launchMarkerRef = useRef<L.Marker | null>(null)
  const panCountRef = useRef(0)

  // Format coordinates
  const formatCoord = useCallback((coord: number, isLat: boolean) => {
    const dir = isLat ? (coord >= 0 ? 'N' : 'S') : (coord >= 0 ? 'E' : 'W')
    const abs = Math.abs(coord)
    const deg = Math.floor(abs)
    const min = ((abs - deg) * 60).toFixed(3)
    return `${deg}° ${min}' ${dir}`
  }, [])

  // Initialize map only once
  useEffect(() => {
    if (!mapContainerRef.current) return
    
    // Check if there's already a map on this container
    if (mapRef.current) return

    // Create map
    const map = L.map(mapContainerRef.current, {
      center: launchPosition,
      zoom: 10,
      zoomControl: false,
      attributionControl: false,
    })
    mapRef.current = map

    // Dark tile layer
    L.tileLayer('https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png', {
      maxZoom: 19,
    }).addTo(map)

    // Add zoom control to bottom right
    L.control.zoom({ position: 'bottomright' }).addTo(map)

    // Launch site marker
    const launchIcon = L.divIcon({
      className: 'launch-marker',
      html: `<div style="
        width: 12px;
        height: 12px;
        background: #22d3d3;
        border-radius: 50%;
        border: 2px solid white;
        box-shadow: 0 0 10px rgba(34, 211, 211, 0.5);
      "></div>`,
      iconSize: [12, 12],
      iconAnchor: [6, 6],
    })

    launchMarkerRef.current = L.marker(launchPosition, { icon: launchIcon })
      .addTo(map)
      .bindPopup('Launch Site')

    // Flight path
    pathRef.current = L.polyline([[launchPosition[0], launchPosition[1]]], {
      color: '#ef4444',
      weight: 3,
      opacity: 0.8,
    }).addTo(map)

    // Current position marker
    markerRef.current = L.circleMarker(launchPosition, {
      radius: 8,
      fillColor: '#ef4444',
      fillOpacity: 1,
      color: '#ffffff',
      weight: 2,
    }).addTo(map)

    return () => {
      // Proper cleanup
      if (pathRef.current) {
        pathRef.current.remove()
        pathRef.current = null
      }
      if (markerRef.current) {
        markerRef.current.remove()
        markerRef.current = null
      }
      if (launchMarkerRef.current) {
        launchMarkerRef.current.remove()
        launchMarkerRef.current = null
      }
      if (mapRef.current) {
        mapRef.current.off()
        mapRef.current.remove()
        mapRef.current = null
      }
    }
  }, []) // Empty dependency - only initialize once

  // Update path and marker position separately (without re-creating map)
  useEffect(() => {
    const map = mapRef.current
    const path = pathRef.current
    const marker = markerRef.current

    if (!map || !path || !marker) return

    // Safely update flight path
    try {
      if (flightPath.length > 0) {
        path.setLatLngs(flightPath)
      }

      // Safely update current position marker
      marker.setLatLng(currentPosition)

      // Pan map to follow rocket (throttled)
      panCountRef.current++
      if (panCountRef.current % 20 === 0) {
        map.panTo(currentPosition, { animate: false })
      }
    } catch {
      // Ignore errors if map elements were destroyed
    }
  }, [currentPosition, flightPath])

  return (
    <div className="relative w-full h-full z-0">
      <div 
        ref={mapContainerRef} 
        className="w-full h-full rounded-lg overflow-hidden"
        style={{ minHeight: '150px' }}
      />
      {/* GPS Overlay */}
      <div className="absolute top-2 left-2 bg-background/80 backdrop-blur-sm rounded px-2 py-1 border border-border/50 z-1000">
        <div className="font-mono text-xs text-foreground">
          <div>{formatCoord(latitude, true)}</div>
          <div>{formatCoord(longitude, false)}</div>
        </div>
      </div>
    </div>
  )
}

// Memoize to prevent unnecessary re-renders
export const FlightMap = memo(FlightMapComponent)
