"use client"

import { Canvas, useFrame } from '@react-three/fiber'
import { OrbitControls, useGLTF } from '@react-three/drei'
import { Suspense, useMemo, useRef, memo } from 'react'
import * as THREE from 'three'

interface RocketMeshProps {
  pitch: number
  yaw: number
  roll: number
}

const ROCKET_MODEL_PATH = '/models/reducido.glb'
const ROCKET_MODEL_SIZE = 5.5
const PLATFORM_HEIGHT = 0.08
const PLATFORM_GAP = 0.15
const PLATFORM_Y = -(ROCKET_MODEL_SIZE / 2) - (PLATFORM_HEIGHT / 2) - PLATFORM_GAP

// Adjust this once if the imported rocket points in the wrong direction.
const ROCKET_MODEL_BASE_ROTATION: [number, number, number] = [0, 0, 0]

function LoadingRocket() {
  return (
    <group scale={0.7}>
      <mesh position={[0, 0, 0]}>
        <cylinderGeometry args={[0.25, 0.3, 2.8, 32]} />
        <meshStandardMaterial color="#94a3b8" metalness={0.4} roughness={0.5} />
      </mesh>
      <mesh position={[0, 1.8, 0]}>
        <coneGeometry args={[0.25, 0.9, 32]} />
        <meshStandardMaterial color="#e2e8f0" metalness={0.4} roughness={0.4} />
      </mesh>
    </group>
  )
}

function ImportedRocketModel() {
  const { scene } = useGLTF(ROCKET_MODEL_PATH)
  const normalizedModel = useMemo(() => {
    const model = scene.clone(true)
    model.rotation.set(...ROCKET_MODEL_BASE_ROTATION)
    model.updateWorldMatrix(true, true)

    const bounds = new THREE.Box3().setFromObject(model)
    const size = bounds.getSize(new THREE.Vector3())
    const center = bounds.getCenter(new THREE.Vector3())
    const maxAxis = Math.max(size.x, size.y, size.z) || 1

    model.traverse((child) => {
      if (child instanceof THREE.Mesh) {
        child.castShadow = true
        child.receiveShadow = true
        child.frustumCulled = false
      }
    })

    return {
      model,
      offset: [-center.x, -center.y, -center.z] as [number, number, number],
      scale: ROCKET_MODEL_SIZE / maxAxis,
    }
  }, [scene])

  return (
    <group scale={normalizedModel.scale}>
      <primitive object={normalizedModel.model} position={normalizedModel.offset} />
    </group>
  )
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
    <group ref={groupRef}>
      <Suspense fallback={<LoadingRocket />}>
        <ImportedRocketModel />
      </Suspense>
    </group>
  )
}

function Platform() {
  return (
    <mesh position={[0, PLATFORM_Y, 0]} rotation={[0, 0, 0]}>
      <cylinderGeometry args={[0.7, 0.8, PLATFORM_HEIGHT, 6]} />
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
        camera={{ position: [6.5, 2.2, 6.5], fov: 40, near: 0.1, far: 100 }}
        style={{ background: 'transparent' }}
      >
        <ambientLight intensity={0.85} />
        <directionalLight position={[6, 8, 5]} intensity={1.35} />
        <directionalLight position={[-6, 4, -4]} intensity={0.7} />
        <pointLight position={[0, -3, 0]} intensity={0.8} color="#ff6600" />
        
        <RocketMesh pitch={pitch} yaw={yaw} roll={roll} />
        <Platform />
        <OrbitControls enablePan={false} minDistance={4} maxDistance={12} />
      </Canvas>
    </div>
  )
}

export const RocketModel = memo(RocketModelComponent)

useGLTF.preload(ROCKET_MODEL_PATH)
