import { TrendingUp, Clock, Train } from 'lucide-react';

function Statistics({ stats }) {
  if (!stats) return null;

  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
      <div className="bg-slate-800 rounded-lg p-6 border border-slate-700">
        <div className="flex items-center gap-3 mb-2">
          <TrendingUp className="w-5 h-5 text-green-400" />
          <h3 className="text-gray-400 text-sm font-medium">Total Predictions</h3>
        </div>
        <p className="text-3xl font-bold">{stats.total_predictions}</p>
        <p className="text-gray-500 text-xs mt-1">Collected over time</p>
      </div>

      <div className="bg-slate-800 rounded-lg p-6 border border-slate-700">
        <div className="flex items-center gap-3 mb-2">
          <Clock className="w-5 h-5 text-blue-400" />
          <h3 className="text-gray-400 text-sm font-medium">Avg Wait Time</h3>
        </div>
        <p className="text-3xl font-bold">
          {stats.avg_wait_minutes > 0 
            ? `${Math.round(stats.avg_wait_minutes)} min`
            : 'N/A'}
        </p>
        <p className="text-gray-500 text-xs mt-1">Average across all trains</p>
      </div>

      <div className="bg-slate-800 rounded-lg p-6 border border-slate-700">
        <div className="flex items-center gap-3 mb-2">
          <Train className="w-5 h-5 text-purple-400" />
          <h3 className="text-gray-400 text-sm font-medium">Stations Tracked</h3>
        </div>
        <p className="text-3xl font-bold">{stats.unique_stations}</p>
        <p className="text-gray-500 text-xs mt-1">Metro Center (A01)</p>
      </div>
    </div>
  );
}

export default Statistics;