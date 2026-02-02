import React from 'react';
import { Device } from '../types';
import { Power, Wifi, WifiOff } from 'lucide-react';

interface Props {
    device: Device;
}

export const DeviceCard: React.FC<Props> = ({ device }) => {
    return (
        <div className="card">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
                <h3 style={{ margin: 0, fontSize: '1.25rem' }}>{device.name}</h3>
                {device.is_online ?
                    <Wifi size={20} color="#10b981" /> :
                    <WifiOff size={20} color="#ef4444" />
                }
            </div>

            <div style={{ color: '#94a3b8', fontSize: '0.9rem', marginBottom: '1.5rem' }}>
                <p style={{ margin: '0.25rem 0' }}>IP: {device.ip}</p>
                <p style={{ margin: '0.25rem 0' }}>Model: {device.model}</p>
                <p style={{ margin: '0.25rem 0' }}>Status: <span style={{ textTransform: 'capitalize' }}>{device.status}</span></p>
            </div>

            <div style={{ display: 'flex', gap: '0.5rem' }}>
                <button
                    style={{
                        width: '100%',
                        display: 'flex',
                        justifyContent: 'center',
                        alignItems: 'center',
                        gap: '0.5rem',
                        backgroundColor: device.status === 'on' ? '#3b82f6' : '#334155'
                    }}
                    onClick={() => alert(`Toggling ${device.name}... (Not implemented)`)}
                >
                    <Power size={18} />
                    {device.status === 'on' ? 'Turn Off' : 'Turn On'}
                </button>
            </div>
        </div>
    );
};
