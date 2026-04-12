"use client"

import { Canvas, useFrame } from '@react-three/fiber'
import { useRef, memo } from 'react'
import * as THREE from 'three'

interface RocketMeshProps {
  pitch: number
  yaw: number
  roll: number
}

function RocketMesh({ pitch, yaw, roll }: RocketMeshProps) {
  const groupRef = useRef<THREE.Group>(null)
  const targetRotation = useRef({ x: 0, y: 0, z: 0 })
  
  // Convert degrees to radians and set target rotation
  targetRotation.current = {
    x: THREE.MathUtils.degToRad(pitch - 90), // Pitch (nose up/down)
    y: THREE.MathUtils.degToRad(yaw), // Yaw (left/right)
    z: THREE.MathUtils.degToRad(roll), // Roll
  }
  
  useFrame(() => {
    if (!groupRef.current) return
    
    // Smooth interpolation
    groupRef.current.rotation.x = THREE.MathUtils.lerp(
      groupRef.current.rotation.x,
      targetRotation.current.x,
      0.08
    )
    groupRef.current.rotation.y = THREE.MathUtils.lerp(
      groupRef.current.rotation.y,
      targetRotation.current.y,
      0.08
    )
    groupRef.current.rotation.z = THREE.MathUtils.lerp(
      groupRef.current.rotation.z,
      targetRotation.current.z,
      0.08
    )
  })
  
  return (
    <group ref={groupRef} scale={0.7}>
      {/* Rocket Body */}
      <mesh position={[0, 0, 0]}>
        <cylinderGeometry args={[0.25, 0.3, 2.8, 32]} />
        <meshStandardMaterial color="#e8e8e8" metalness={0.6} roughness={0.3} />
      </mesh>
      
      {/* Nose Cone */}
      <mesh position={[0, 1.8, 0]}>
        <coneGeometry args={[0.25, 0.9, 32]} />
        <meshStandardMaterial color="#e8e8e8" metalness={0.6} roughness={0.3} />
      </mesh>
      
      {/* Red tip */}
      <mesh position={[0, 2.15, 0]}>
        <coneGeometry args={[0.08, 0.2, 16]} />
        <meshStandardMaterial color="#ef4444" metalness={0.4} roughness={0.5} />
      </mesh>
      
      {/* University Label Band */}
      <mesh position={[0, 0.3, 0]}>
        <cylinderGeometry args={[0.27, 0.27, 0.6, 32]} />
        <meshStandardMaterial color="#1e3a5f" metalness={0.4} roughness={0.5} />
      </mesh>
      
      {/* Fin 1 */}
      <mesh position={[0.32, -1.1, 0]} rotation={[0, 0, Math.PI / 8]}>
        <boxGeometry args={[0.35, 0.7, 0.04]} />
        <meshStandardMaterial color="#1a1a2e" metalness={0.5} roughness={0.4} />
      </mesh>
      
      {/* Fin 2 */}
      <mesh position={[-0.32, -1.1, 0]} rotation={[0, 0, -Math.PI / 8]}>
        <boxGeometry args={[0.35, 0.7, 0.04]} />
        <meshStandardMaterial color="#1a1a2e" metalness={0.5} roughness={0.4} />
      </mesh>
      
      {/* Fin 3 */}
      <mesh position={[0, -1.1, 0.32]} rotation={[Math.PI / 8, 0, 0]}>
        <boxGeometry args={[0.04, 0.7, 0.35]} />
        <meshStandardMaterial color="#1a1a2e" metalness={0.5} roughness={0.4} />
      </mesh>
      
      {/* Fin 4 */}
      <mesh position={[0, -1.1, -0.32]} rotation={[-Math.PI / 8, 0, 0]}>
        <boxGeometry args={[0.04, 0.7, 0.35]} />
        <meshStandardMaterial color="#1a1a2e" metalness={0.5} roughness={0.4} />
      </mesh>
      
      {/* Engine Nozzle */}
      <mesh position={[0, -1.55, 0]}>
        <cylinderGeometry args={[0.2, 0.12, 0.35, 32]} />
        <meshStandardMaterial color="#2a2a2a" metalness={0.8} roughness={0.2} />
      </mesh>
      
      {/* Engine Glow */}
      <mesh position={[0, -1.85, 0]}>
        <coneGeometry args={[0.1, 0.5, 16]} />
        <meshBasicMaterial color="#ff6600" transparent opacity={0.85} />
      </mesh>
      <mesh position={[0, -1.95, 0]}>
        <coneGeometry args={[0.06, 0.4, 16]} />
        <meshBasicMaterial color="#ffaa00" transparent opacity={0.9} />
      </mesh>
    </group>
  )
}

function Compass() {
  return (
    <group position={[2, 2, 0]} rotation={[Math.PI / 2, 0, 0]}>
      {/* Compass ring */}
      <mesh>
        <ringGeometry args={[0.28, 0.35, 32]} />
        <meshBasicMaterial color="#22d3d3" transparent opacity={0.4} side={THREE.DoubleSide} />
      </mesh>
      
      {/* N marker - triangle pointing up */}
      <mesh position={[0, 0.45, 0.01]}>
        <coneGeometry args={[0.06, 0.12, 3]} />
        <meshBasicMaterial color="#ef4444" />
      </mesh>
      
      {/* S marker - small sphere */}
      <mesh position={[0, -0.45, 0.01]}>
        <sphereGeometry args={[0.04, 8, 8]} />
        <meshBasicMaterial color="#ffffff" />
      </mesh>
      
      {/* E marker - small sphere */}
      <mesh position={[0.45, 0, 0.01]}>
        <sphereGeometry args={[0.04, 8, 8]} />
        <meshBasicMaterial color="#ffffff" />
      </mesh>
      
      {/* W marker - small sphere */}
      <mesh position={[-0.45, 0, 0.01]}>
        <sphereGeometry args={[0.04, 8, 8]} />
        <meshBasicMaterial color="#ffffff" />
      </mesh>
      
      {/* Center dot */}
      <mesh position={[0, 0, 0.01]}>
        <circleGeometry args={[0.04, 16]} />
        <meshBasicMaterial color="#ef4444" />
      </mesh>
    </group>
  )
}

function Platform() {
  return (
    <mesh position={[0, -2.2, 0]} rotation={[0, 0, 0]}>
      <cylinderGeometry args={[0.7, 0.8, 0.08, 6]} />
      <meshStandardMaterial color="#334155" metalness={0.3} roughness={0.7} />
    </mesh>
  )
}

interface RocketModelProps {
  pitch: number
  yaw: number
  roll: number
}

function RocketModelComponent({ pitch, yaw, roll }: RocketModelProps) {
  return (
    <div className="w-full h-full">
      <Canvas
        camera={{ position: [4.5, 1.5, 4.5], fov: 32 }}
        style={{ background: 'transparent' }}
      >
        <ambientLight intensity={0.5} />
        <directionalLight position={[5, 5, 5]} intensity={1.2} />
        <directionalLight position={[-5, 3, -5]} intensity={0.4} />
        <pointLight position={[0, -3, 0]} intensity={0.6} color="#ff6600" />
        
        <RocketMesh pitch={pitch} yaw={yaw} roll={roll} />
        <Platform />
        <Compass />
      </Canvas>
    </div>
  )
}

export const RocketModel = memo(RocketModelComponent)
