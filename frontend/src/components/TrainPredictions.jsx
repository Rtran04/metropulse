import { Train, Users } from 'lucide-react';

function TrainPredictions({ predictions, loading, getLineColor, compact = false }) {
  const formatMinutes = (min) => {
    if (min === 'ARR') return 'Arriving';
    if (min === 'BRD') return 'Boarding';
    if (min === '' || min === '0') return 'Now';
    return `${min} min`;
  };

  const getStatusColor = (min) => {
    if (min === 'ARR' || min === 'BRD') return 'text-green-400';
    if (min === '' || min === '0') return 'text-yellow-400';
    const minutes = parseInt(min);
    if (minutes <= 2) return 'text-yellow-400';
    if (minutes <= 5) return 'text-blue-400';
    return 'text-gray-400';
  };

  if (loading && predictions.length === 0) {
    return (
      <div className="bg-slate-800 rounded-lg p-12 border border-slate-700">
        <div className="flex flex-col items-center justify-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500 mb-4"></div>
          <p className="text-gray-400">Loading train predictions...</p>
        </div>
      </div>
    );
  }

  if (predictions.length === 0) {
    return (
      <div className="bg-slate-800 rounded-lg p-12 border border-slate-700">
        <div className="flex flex-col items-center justify-center">
          <Train className="w-16 h-16 text-gray-600 mb-4" />
          <p className="text-gray-400 text-lg">No trains predicted at this time</p>
        </div>
      </div>
    );
  }

  const groupedPredictions = predictions.reduce((acc, train) => {
    const direction = train.DestinationName;
    if (!acc[direction]) {
      acc[direction] = [];
    }
    acc[direction].push(train);
    return acc;
  }, {});

return (
    <div className="space-y-4">
        {!compact && (
        <h2 className="text-2xl font-semibold mb-4 flex items-center gap-2">
            <Train className="w-6 h-6" />
            Arriving Trains
        </h2>
        )}
    
    {Object.entries(groupedPredictions).map(([direction, trains]) => (
        <div key={direction} className="bg-slate-800 rounded-lg border border-slate-700 overflow-hidden">
          <div className="bg-slate-700 px-6 py-3 border-b border-slate-600">
            <h3 className="font-semibold text-lg">To {direction}</h3>
          </div>
          <div className="divide-y divide-slate-700">
            {trains.map((train, index) => (
              <div
                key={index}
                className="px-6 py-4 hover:bg-slate-700/50 transition-colors"
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-4">
                    <div className={`${getLineColor(train.Line)} w-16 h-16 rounded-lg flex items-center justify-center font-bold text-white text-lg shadow-lg`}>
                      {train.Line}
                    </div>
                    
                    <div>
                      <div className="flex items-center gap-2 mb-1">
                        <p className="text-xl font-semibold">{train.DestinationName}</p>
                        <span className="text-gray-500 text-sm">•</span>
                        <span className="text-gray-400 text-sm">{train.Line} Line</span>
                      </div>
                      <div className="flex items-center gap-3 text-sm text-gray-400">
                        <div className="flex items-center gap-1">
                          <Users className="w-4 h-4" />
                          <span>{train.Car} cars</span>
                        </div>
                        <span>•</span>
                        <span>Group {train.Group}</span>
                      </div>
                    </div>
                  </div>

                  <div className="text-right">
                    <div className={`text-3xl font-bold ${getStatusColor(train.Min)}`}>
                      {formatMinutes(train.Min)}
                    </div>
                    {train.Min !== 'ARR' && train.Min !== 'BRD' && (
                      <p className="text-gray-500 text-sm mt-1">until arrival</p>
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}

export default TrainPredictions;