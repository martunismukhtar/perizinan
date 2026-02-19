import React from 'react'

export default function Drawing() {
  return (
    <div className="h-screen flex flex-col">
      <div className="p-6 bg-white shadow">
        <h1 className="text-3xl font-bold">Drawing Tools</h1>
        <p className="text-gray-600">Draw geometries on the map</p>
      </div>
      <div className="flex-1 bg-gray-100 flex items-center justify-center">
        <div className="bg-white rounded-lg shadow p-6">
          <p className="text-gray-600">Drawing functionality coming soon...</p>
          <p className="text-sm text-gray-500 mt-2">Tools: Point, Line, Polygon, Rectangle, Circle</p>
        </div>
      </div>
    </div>
  )
}
