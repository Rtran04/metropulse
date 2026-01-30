import { useState, useEffect } from 'react';
import axios from 'axios';
import { Train, Clock, AlertCircle, TrendingUp, RefreshCw, MapPin } from 'lucide-react';
import StationCard from './components/StationCard';
import './index.css';

const API_BASE_URL = 'http://localhost:8080';

// Station definitions
const STATIONS = [
  { name: 'Metro Center', codes: ['A01', 'C01'], lines: ['Red', 'Blue', 'Orange', 'Silver'] },
  { name: 'Gallery Place', codes: ['B01', 'F01'], lines: ['Red', 'Green', 'Yellow'] },
  { name: "L'Enfant Plaza", codes: ['D03', 'F03'], lines: ['Blue', 'Orange', 'Silver', 'Green', 'Yellow'] },
];

function App() {
  const [allPredictions, setAllPredictions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [lastUpdate, setLastUpdate] = useState(null);

 const fetchData = async () => {
  try {
    setLoading(true);
    setError(null);

    // Query database for recent predictions from all stations
    const predResponse = await axios.get(`${API_BASE_URL}/db/predictions?hours=1&limit=200`);
    
    // Transform database format to match what components expect
    if (predResponse.data.predictions) {
      const transformedPredictions = predResponse.data.predictions.map(p => ({
        Car: p.CarCount?.toString() || '',
        Destination: p.Destination || '',
        DestinationCode: p.DestinationCode || '',
        DestinationName: p.DestinationName || '',
        Group: p.TrainGroup || '',
        Line: p.Line || '',
        LocationCode: p.LocationCode || '',
        LocationName: p.LocationName || '',
        Min: p.MinutesAway || '',
      }));
      
      setAllPredictions(transformedPredictions);
    }
    
    setLastUpdate(new Date());
    setLoading(false);
  } catch (err) {
    console.error('Error fetching data:', err);
    setError('Failed to fetch data. Is the backend running?');
    setLoading(false);
  }
};

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, []);

  const getLineColor = (line) => {
    const colors = {
      RD: 'bg-red-600',
      BL: 'bg-blue-600',
      OR: 'bg-orange-500',
      SV: 'bg-gray-400',
      GR: 'bg-green-600',
      YL: 'bg-yellow-400',
    };
    return colors[line] || 'bg-gray-500';
  };

  // Group predictions by station
  const getPredictionsByStation = (stationCodes) => {
    return allPredictions.filter(train => 
      stationCodes.includes(train.LocationCode)
    );
  };

  if (error) {
    return (
      <div className="min-h-screen bg-slate-900 flex items-center justify-center">
        <div className="bg-red-900/20 border border-red-500 rounded-lg p-6 max-w-md">
          <div className="flex items-center gap-3 text-red-400 mb-2">
            <AlertCircle className="w-6 h-6" />
            <h2 className="text-xl font-semibold">Connection Error</h2>
          </div>
          <p className="text-gray-300">{error}</p>
          <button
            onClick={fetchData}
            className="mt-4 bg-red-600 hover:bg-red-700 text-white px-4 py-2 rounded-lg transition-colors"
          >
            Retry
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-900 text-white">
      <header className="bg-slate-800 border-b border-slate-700 shadow-lg">
        <div className="container mx-auto px-4 py-6">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <Train className="w-8 h-8 text-blue-400" />
              <div>
                <h1 className="text-3xl font-bold">MetroPulse</h1>
                <p className="text-gray-400 text-sm">Real-Time DC Metro Tracker • All Lines</p>
              </div>
            </div>
            <button
              onClick={fetchData}
              disabled={loading}
              className="flex items-center gap-2 bg-blue-600 hover:bg-blue-700 disabled:bg-gray-600 px-4 py-2 rounded-lg transition-colors"
            >
              <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
              Refresh
            </button>
          </div>
        </div>
      </header>

      <main className="container mx-auto px-4 py-8">
        {/* System Status */}
        <div className="bg-slate-800 rounded-lg p-6 mb-6 border border-slate-700">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <MapPin className="w-6 h-6 text-blue-400" />
              <div>
                <h2 className="text-xl font-semibold">Tracking {STATIONS.length} Major Stations</h2>
                <p className="text-gray-400 text-sm">All 6 Metro Lines • Real-time Updates</p>
              </div>
            </div>
            {lastUpdate && (
              <div className="flex items-center gap-2 text-gray-400">
                <Clock className="w-4 h-4" />
                <span className="text-sm">
                  Updated: {lastUpdate.toLocaleTimeString()}
                </span>
              </div>
            )}
          </div>
        </div>

        {/* Statistics */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-8">
          <div className="bg-slate-800 rounded-lg p-6 border border-slate-700">
            <div className="flex items-center gap-3 mb-2">
              <TrendingUp className="w-5 h-5 text-green-400" />
              <h3 className="text-gray-400 text-sm font-medium">Active Predictions</h3>
            </div>
            <p className="text-3xl font-bold">{allPredictions.length}</p>
          </div>
          <div className="bg-slate-800 rounded-lg p-6 border border-slate-700">
            <div className="flex items-center gap-3 mb-2">
              <MapPin className="w-5 h-5 text-blue-400" />
              <h3 className="text-gray-400 text-sm font-medium">Stations Tracked</h3>
            </div>
            <p className="text-3xl font-bold">{STATIONS.length}</p>
          </div>
          <div className="bg-slate-800 rounded-lg p-6 border border-slate-700">
            <div className="flex items-center gap-3 mb-2">
              <Train className="w-5 h-5 text-purple-400" />
              <h3 className="text-gray-400 text-sm font-medium">Metro Lines</h3>
            </div>
            <p className="text-3xl font-bold">6</p>
          </div>
        </div>

        {/* Station Cards */}
        <div className="space-y-8">
          {STATIONS.map((station) => (
            <StationCard
              key={station.name}
              station={station}
              predictions={getPredictionsByStation(station.codes)}
              loading={loading}
              getLineColor={getLineColor}
            />
          ))}
        </div>
      </main>

      <footer className="bg-slate-800 border-t border-slate-700 mt-12">
        <div className="container mx-auto px-4 py-6 text-center text-gray-400">
          <p className="text-sm">
            Data from WMATA API • Updates every 30 seconds • Built with Go, Kafka, and React
          </p>
        </div>
      </footer>
    </div>
  );
}

export default App;