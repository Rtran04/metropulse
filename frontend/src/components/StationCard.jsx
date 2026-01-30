import { Train, MapPin } from 'lucide-react';
import TrainPredictions from './TrainPredictions';

function StationCard({ station, predictions, loading, getLineColor }) {
  return (
    <div className="bg-slate-800 rounded-lg border border-slate-700 overflow-hidden">
      {/* Station Header */}
      <div className="bg-gradient-to-r from-slate-700 to-slate-800 px-6 py-4 border-b border-slate-600">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <MapPin className="w-6 h-6 text-blue-400" />
            <div>
              <h2 className="text-2xl font-semibold">{station.name}</h2>
              <p className="text-gray-400 text-sm">
                {station.lines.join(' • ')} {station.lines.length > 1 ? 'Lines' : 'Line'}
              </p>
            </div>
          </div>
            <div className="flex gap-2">
            {station.lines.map(line => {
                const getLineBadgeClass = (lineName) => {
                const badges = {
                    'Red': 'bg-red-600 text-white',
                    'Blue': 'bg-blue-600 text-white',
                    'Orange': 'bg-orange-500 text-white',
                    'Silver': 'bg-gray-400 text-gray-900',  // Dark text for silver
                    'Green': 'bg-green-600 text-white',
                    'Yellow': 'bg-yellow-400 text-gray-900',  // Dark text for yellow
                };
                return badges[lineName] || 'bg-gray-500 text-white';
                };
                
                return (
                <div key={line} className={`${getLineBadgeClass(line)} px-3 py-1 rounded text-sm font-semibold shadow-sm`}>
                    {line}
                </div>
                );
            })}
            </div>
        </div>
      </div>

      {/* Predictions */}
      <div className="p-6">
        {predictions.length === 0 && !loading ? (
          <div className="flex flex-col items-center justify-center py-12">
            <Train className="w-12 h-12 text-gray-600 mb-3" />
            <p className="text-gray-400">No trains predicted at this station</p>
          </div>
        ) : (
          <TrainPredictions 
            predictions={predictions}
            loading={loading}
            getLineColor={getLineColor}
            compact={true}
          />
        )}
      </div>
    </div>
  );
}

export default StationCard;