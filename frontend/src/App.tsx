import { useEffect, useState } from 'react';
import { Device } from './types';
import { DeviceCard } from './components/DeviceCard';
import { DeviceManager } from './components/DeviceManager';
import { RefreshCw, LayoutDashboard, Settings } from 'lucide-react';

function App() {
    const [devices, setDevices] = useState<Device[]>([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [activeTab, setActiveTab] = useState<'dashboard' | 'management'>('dashboard');

    const fetchDevices = async () => {
        setLoading(true);
        setError(null);
        try {
            const response = await fetch('/api/devices');
            if (!response.ok) {
                // Handle error, fallback to mock if needed, or consistent error state
                throw new Error(`Error: ${response.statusText}`);
            }
            const data = await response.json();
            setDevices(data);
        } catch (err) {
            console.error("Failed to fetch devices:", err);
            setError("Failed to connect to backend. Is it running?");
            // Fallback for verification/demo (keep this logic for now)
            if (import.meta.env.DEV) {
                setDevices([
                    { id: '1', name: 'Living Room Light', ip: '192.168.1.50', model: 'Shelly 1', is_online: true, last_seen: '', status: 'on' },
                    { id: '2', name: 'Kitchen Strip', ip: '192.168.1.51', model: 'Shelly RGBW2', is_online: true, last_seen: '', status: 'off' },
                ]);
            }
        } finally {
            setLoading(false);
        }
    };

    const updateDevice = async (updatedDevice: Device) => {
        try {
            const response = await fetch(`/api/devices/${updatedDevice.id}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(updatedDevice)
            });

            if (!response.ok) throw new Error("Failed to update");

            // Update local state to reflect change immediately
            setDevices(prev => prev.map(d => d.id === updatedDevice.id ? updatedDevice : d));
        } catch (err) {
            console.error("Update failed", err);
            alert("Failed to save changes.");
        }
    };

    useEffect(() => {
        fetchDevices();
    }, []);

    return (
        <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem' }}>
                <h1 style={{ margin: 0 }}>Shelly Dashboard</h1>

                <div style={{ display: 'flex', gap: '1rem' }}>
                    <button
                        className={activeTab === 'dashboard' ? '' : 'outline'}
                        style={{ background: activeTab === 'dashboard' ? 'var(--primary)' : 'transparent', border: activeTab === 'dashboard' ? 'none' : '1px solid #475569' }}
                        onClick={() => setActiveTab('dashboard')}
                    >
                        <LayoutDashboard size={18} style={{ marginRight: '8px', verticalAlign: 'text-bottom' }} />
                        Dashboard
                    </button>
                    <button
                        className={activeTab === 'management' ? '' : 'outline'}
                        style={{ background: activeTab === 'management' ? 'var(--primary)' : 'transparent', border: activeTab === 'management' ? 'none' : '1px solid #475569' }}
                        onClick={() => setActiveTab('management')}
                    >
                        <Settings size={18} style={{ marginRight: '8px', verticalAlign: 'text-bottom' }} />
                        Manage
                    </button>
                </div>
            </div>

            <div style={{ marginBottom: '1rem', display: 'flex', justifyContent: 'flex-end' }}>
                <button className="refresh-btn" onClick={fetchDevices} disabled={loading} style={{ marginBottom: 0 }}>
                    <RefreshCw size={18} className={loading ? "spin" : ""} />
                    Refresh
                </button>
            </div>

            {error && (
                <div style={{ color: '#fbbf24', marginBottom: '1rem', padding: '1rem', border: '1px solid #fbbf24', borderRadius: '8px' }}>
                    Warning: {error}
                </div>
            )}

            {loading && devices.length === 0 ? (
                <div className="loading">Scanning network...</div>
            ) : (
                <>
                    {activeTab === 'dashboard' ? (
                        <div className="dashboard-grid">
                            {devices.map(device => (
                                <DeviceCard key={device.id} device={device} />
                            ))}
                            {devices.length === 0 && !loading && <p>No devices found.</p>}
                        </div>
                    ) : (
                        <DeviceManager devices={devices} onUpdateDevice={updateDevice} />
                    )}
                </>
            )}
        </div>
    );
}

export default App;
