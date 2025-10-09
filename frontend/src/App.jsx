import { useState } from 'react'
import './App.css'
import UploadSnapshot from './components/UploadSnapshot'
import HostList from './components/HostList'
import SnapshotHistory from './components/SnapshotHistory'
import DiffViewer from './components/DiffViewer'

/**
 * Main application component that orchestrates the host diff workflow.
 * Manages state for selected hosts, snapshots, and triggers for data refresh.
 */
function App() {
  // State management for the application workflow
  const [selectedHost, setSelectedHost] = useState('')
  const [selectedSnapshots, setSelectedSnapshots] = useState([])
  const [refreshTrigger, setRefreshTrigger] = useState(0)

  // Trigger host list refresh after successful upload
  const handleUploadSuccess = () => setRefreshTrigger((prev) => prev + 1)

  // Handle host selection and reset snapshot selection
  const handleHostSelect = (host) => {
    setSelectedHost(host)
    setSelectedSnapshots([]) // Clear previous selections
  }

  // Handle snapshot selection with max 2 snapshots for comparison
  const handleSnapshotSelect = (snapshot) => {
    setSelectedSnapshots((prev) => {
      const exists = prev.find((s) => s.id === snapshot.id)
      if (exists) return prev.filter((s) => s.id !== snapshot.id) // Deselect if already selected
      if (prev.length >= 2) return [prev[1], snapshot] // Replace oldest selection
      return [...prev, snapshot] // Add to selection
    })
  }

  return (
    <div className="app">
      {/* Header Card */}
      <div className="header-card">
        <div className="header-content">
          <h1 className="header-title">HOST DIFF TOOL</h1>
        </div>
      </div>

      {/* Main Content */}
      <div className="main-grid">
        {/* Left Column */}
        <div className="column">
          {/* Upload Section */}
          <div className="card">
            <h2 className="card-title">UPLOAD SNAPSHOT</h2>
            <UploadSnapshot onUploadSuccess={handleUploadSuccess} />
          </div>

          {/* Hosts Section */}
          <div className="card">
            <h2 className="card-title">HOSTS</h2>
            <HostList onHostSelect={handleHostSelect} refreshTrigger={refreshTrigger} />
          </div>
        </div>

        {/* Right Column */}
        <div className="column">
          {/* Snapshots Section */}
          <div className="card">
            <h2 className="card-title">
              {selectedHost ? `SNAPSHOTS FOR ${selectedHost.toUpperCase()}` : 'SNAPSHOTS'}
            </h2>
            <SnapshotHistory
              selectedHost={selectedHost}
              onSnapshotSelect={handleSnapshotSelect}
              selectedSnapshots={selectedSnapshots}
            />
          </div>

          {/* Diff Section */}
          <div className="card">
            <h2 className="card-title">DIFF COMPARISON</h2>
            <DiffViewer
              selectedHost={selectedHost}
              selectedSnapshots={selectedSnapshots}
            />
          </div>
        </div>
      </div>
    </div>
  )
}

export default App
