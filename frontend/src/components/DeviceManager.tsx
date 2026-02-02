import React, { useState } from 'react';
import { Device } from '../types';
import { Save, X, Edit2 } from 'lucide-react';

interface Props {
    devices: Device[];
    onUpdateDevice: (device: Device) => Promise<void>;
}

export const DeviceManager: React.FC<Props> = ({ devices, onUpdateDevice }) => {
    const [editingId, setEditingId] = useState<string | null>(null);
    const [editName, setEditName] = useState('');

    const startEdit = (device: Device) => {
        setEditingId(device.id);
        setEditName(device.name);
    };

    const cancelEdit = () => {
        setEditingId(null);
        setEditName('');
    };

    const saveEdit = async (device: Device) => {
        if (!editName.trim()) return;

        await onUpdateDevice({
            ...device,
            name: editName
        });
        setEditingId(null);
    };

    return (
        <div className="card" style={{ overflowX: 'auto' }}>
            <h2 style={{ marginTop: 0 }}>Device Management</h2>
            <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left' }}>
                <thead>
                    <tr style={{ borderBottom: '1px solid var(--border-card)' }}>
                        <th style={{ padding: '1rem' }}>Name</th>
                        <th style={{ padding: '1rem' }}>IP Address</th>
                        <th style={{ padding: '1rem' }}>Model</th>
                        <th style={{ padding: '1rem' }}>Status</th>
                        <th style={{ padding: '1rem' }}>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {devices.map(device => (
                        <tr key={device.id} style={{ borderBottom: '1px solid rgba(255,255,255,0.05)' }}>
                            <td style={{ padding: '1rem' }}>
                                {editingId === device.id ? (
                                    <input
                                        value={editName}
                                        onChange={e => setEditName(e.target.value)}
                                        style={{
                                            background: 'rgba(0,0,0,0.3)',
                                            border: '1px solid #3b82f6',
                                            padding: '0.4rem',
                                            borderRadius: '4px',
                                            color: 'white',
                                            width: '100%'
                                        }}
                                    />
                                ) : (
                                    <span style={{ fontWeight: 500 }}>{device.name}</span>
                                )}
                            </td>
                            <td style={{ padding: '1rem', fontFamily: 'monospace' }}>{device.ip}</td>
                            <td style={{ padding: '1rem' }}>{device.model}</td>
                            <td style={{ padding: '1rem' }}>
                                <span className={device.is_online ? "status-indicator status-online" : "status-indicator status-offline"}></span>
                                {device.is_online ? 'Online' : 'Offline'}
                            </td>
                            <td style={{ padding: '1rem' }}>
                                {editingId === device.id ? (
                                    <div style={{ display: 'flex', gap: '0.5rem' }}>
                                        <button
                                            onClick={() => saveEdit(device)}
                                            style={{ padding: '0.4rem', background: 'var(--success)', border: 'none' }}
                                            title="Save"
                                        >
                                            <Save size={16} />
                                        </button>
                                        <button
                                            onClick={cancelEdit}
                                            style={{ padding: '0.4rem', background: '#334155', border: 'none' }}
                                            title="Cancel"
                                        >
                                            <X size={16} />
                                        </button>
                                    </div>
                                ) : (
                                    <button
                                        onClick={() => startEdit(device)}
                                        style={{ padding: '0.4rem', background: 'transparent', border: '1px solid #475569' }}
                                        title="Edit Name"
                                    >
                                        <Edit2 size={16} />
                                    </button>
                                )}
                            </td>
                        </tr>
                    ))}
                    {devices.length === 0 && (
                        <tr>
                            <td colSpan={5} style={{ padding: '2rem', textAlign: 'center', color: '#64748b' }}>
                                No devices found.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </div>
    );
};
