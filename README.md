# Host Diff Tool

A minimal web application for comparing host snapshots over time. Upload JSON snapshots, view host history, and generate structured diffs to identify changes in ports, services, vulnerabilities, and software versions.

## Features

- **Snapshot Upload**: Upload JSON host snapshots with automatic host/timestamp extraction from filenames
- **Host Management**: View all monitored hosts with snapshot counts and last-seen timestamps
- **Snapshot History**: Browse chronological snapshots for any host
- **Diff Comparison**: Select two snapshots to see structured differences
- **Change Detection**: Identifies changes in:
  - Open/closed ports
  - Added/removed/updated services
  - New/remediated vulnerabilities (CVEs)
  - Software version changes

## Quick Start

### Prerequisites
- Docker and Docker Compose

### Running the Application

1. Clone the repository
2. Run the application:
   ```bash
   docker compose up
   ```
3. Access the application at `http://localhost:3000`
4. Backend API available at `http://localhost:8080`

The application will automatically:
- Build the Go backend with SQLite database
- Build the React frontend with nginx
- Set up API proxying between frontend and backend
- Create persistent storage for snapshots

## Usage

1. **Upload Snapshots**: Use the upload form to add JSON snapshot files
2. **Select Host**: Click on a host card to view its snapshot history
3. **Compare Snapshots**: Select two snapshots from the history to generate a diff
4. **View Changes**: Review the structured diff showing ports, services, vulnerabilities, and software changes

## Architecture

### Backend (Go)
- **Framework**: Standard `net/http` with Chi router
- **Database**: SQLite with prepared statements for performance
- **Storage**: Raw JSON snapshots with extracted metadata
- **API**: RESTful endpoints for CRUD operations and diff generation

### Frontend (React)
- **Framework**: React 19 with Vite
- **Styling**: Custom CSS with Censys brand colors
- **State Management**: React hooks for component state
- **UI**: Modular card-based design

### Database Schema
```sql
CREATE TABLE snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host TEXT NOT NULL,
    timestamp TEXT NOT NULL,
    os TEXT,
    raw_json TEXT NOT NULL,
    UNIQUE(host, timestamp)
);
```

## API Endpoints

- `GET /healthz` - Health check
- `POST /api/snapshots` - Upload new snapshot
- `GET /api/hosts` - List all hosts with counts
- `GET /api/hosts/{host}/snapshots` - List snapshots for host
- `GET /api/diff?host={host}&idA={id1}&idB={id2}` - Generate diff

## Development Assumptions

1. **File Format**: Snapshot files follow the naming convention `host_{ip}_{timestamp}.json`
2. **Timestamp Format**: RFC3339 format (e.g., `2025-01-01T12:00:00Z`)
3. **JSON Structure**: Snapshots contain `services`, `vulnerabilities`, and `software` arrays
4. **Host Identification**: Hosts are identified by IP address or hostname
5. **Duplicate Prevention**: Same host+timestamp combinations are rejected
6. **Data Persistence**: SQLite database persists between container restarts

## Testing

### Manual Testing
1. Start the application with `docker compose up`
2. Upload sample snapshot files (provided in the project)
3. Verify hosts appear in the host list
4. Select a host and view its snapshot history
5. Select two snapshots and verify diff generation
6. Test error handling with invalid files

### Sample Data
The project includes sample snapshot files demonstrating:
- Multiple hosts with different IP addresses
- Multiple snapshots per host at different timestamps
- Changes in ports, services, vulnerabilities, and software versions

## Future Enhancements

Given more time, the following improvements would be valuable:

### Immediate Next Steps
- **Bulk Upload**: Upload multiple snapshot files at once
- **Search & Filter**: Find hosts by IP or filter snapshots by date range
- **Export Results**: Download diff reports as CSV or JSON
- **Better Error Handling**: More specific error messages and recovery suggestions
- **Proper Unique IDs**: Apply More Unique IDs as opposed to going in order

### User Experience Improvements
- **Visual Diff Display**: Color-coded side-by-side comparison view
- **Snapshot Metadata**: Show file upload time, size, and source information

### Production Readiness
- **Authentication**: Basic user login and session management
- **Database Optimization**: Indexes and query performance tuning
- **API Rate Limiting**: Prevent abuse and ensure fair usage
- **Logging & Monitoring**: Application metrics and error tracking
- **Backup Strategy**: Automated database backups

### Scalability Considerations
- **PostgreSQL Migration**: Move from SQLite for multi-user scenarios
- **Caching Layer**: Redis for frequently accessed snapshots
- **File Storage**: Move large JSON files to object storage (S3)
- **Load Balancing**: Support multiple backend instances

These enhancements would address real-world deployment needs and user feedback that would emerge from actual usage.

## License

This project was created as a technical assessment and is not intended for production use without additional security and scalability considerations.