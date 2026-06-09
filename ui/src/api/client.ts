export type AudioInputType = 'silence' | 'test_tone' | 'file';

export interface AudioInput {
  type: AudioInputType;
  file?: string;
}

export interface StationStatus {
  username: string;
  isLive: boolean;
  segmentCount: number;
  listenerCount: number;
  isRelaying: boolean;
  isIngesting: boolean;
  audioInput: AudioInput;
  isStatic: boolean;
}

export interface Follower {
  actor_url: string;
  inbox_url: string;
}

export interface RegistrationRecord {
  id: number;
  username: string;
  display_name: string;
  summary: string;
  status: string;
  created_at: string;
}

export class AdminClient {
  private token: string;
  private baseURL: string;

  constructor(token: string, baseURL = '') {
    this.token = token;
    this.baseURL = baseURL;
  }

  setToken(token: string) {
    this.token = token;
  }

  private headers(): HeadersInit {
    return { 'Authorization': `Bearer ${this.token}`, 'Content-Type': 'application/json' };
  }

  async listStations(): Promise<StationStatus[]> {
    const r = await fetch(`${this.baseURL}/admin/stations`, { headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
    return r.json();
  }

  async startStream(username: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/stream/start`, { method: 'POST', headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
  }

  async stopStream(username: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/stream/stop`, { method: 'POST', headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
  }

  async startRelay(username: string, sourceURL: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/relay/start`, {
      method: 'POST', headers: this.headers(),
      body: JSON.stringify({ source_url: sourceURL }),
    });
    if (!r.ok) throw new Error(`${r.status}`);
  }

  async stopRelay(username: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/relay/stop`, { method: 'POST', headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
  }

  async startIngest(username: string, audioType?: string, audioFile?: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/ingest/start`, {
      method: 'POST', headers: this.headers(),
      body: JSON.stringify({ audio_type: audioType ?? '', audio_file: audioFile ?? '' }),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  async stopIngest(username: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/ingest/stop`, { method: 'POST', headers: this.headers() });
    if (!r.ok) throw new Error(await r.text());
  }

  async createChannel(data: {
    username: string;
    name?: string;
    summary?: string;
    relay_policy?: string;
    license_territory?: string[];
  }): Promise<StationStatus> {
    const r = await fetch(`${this.baseURL}/admin/channels`, {
      method: 'POST', headers: this.headers(),
      body: JSON.stringify(data),
    });
    if (!r.ok) throw new Error(await r.text());
    return r.json();
  }

  async deleteChannel(username: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/channels/${username}`, {
      method: 'DELETE', headers: this.headers(),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  async setAudioInput(username: string, input: AudioInput): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/ingest/input`, {
      method: 'POST', headers: this.headers(),
      body: JSON.stringify(input),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  // Allowlist
  async listAllowlist(username: string): Promise<string[]> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/allowlist`, { headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
    return r.json();
  }

  async addAllowlist(username: string, actorURL: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/allowlist`, {
      method: 'POST', headers: this.headers(),
      body: JSON.stringify({ actor_url: actorURL }),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  async removeAllowlist(username: string, actorURL: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/allowlist`, {
      method: 'DELETE', headers: this.headers(),
      body: JSON.stringify({ actor_url: actorURL }),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  // Block list
  async listBlocked(username: string): Promise<string[]> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/blocked`, { headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
    return r.json();
  }

  async addBlock(username: string, actorURL: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/blocked`, {
      method: 'POST', headers: this.headers(),
      body: JSON.stringify({ actor_url: actorURL }),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  async removeBlock(username: string, actorURL: string): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/blocked`, {
      method: 'DELETE', headers: this.headers(),
      body: JSON.stringify({ actor_url: actorURL }),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  // Followers
  async listFollowers(username: string): Promise<Follower[]> {
    const r = await fetch(`${this.baseURL}/admin/stations/${username}/followers`, { headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
    return r.json();
  }

  // Registrations
  async listRegistrations(status?: string): Promise<RegistrationRecord[]> {
    const qs = status ? `?status=${encodeURIComponent(status)}` : '';
    const r = await fetch(`${this.baseURL}/admin/registrations${qs}`, { headers: this.headers() });
    if (!r.ok) throw new Error(`${r.status}`);
    return r.json();
  }

  async approveRegistration(id: number): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/registrations/${id}/approve`, {
      method: 'POST', headers: this.headers(),
    });
    if (!r.ok) throw new Error(await r.text());
  }

  async rejectRegistration(id: number): Promise<void> {
    const r = await fetch(`${this.baseURL}/admin/registrations/${id}/reject`, {
      method: 'POST', headers: this.headers(),
    });
    if (!r.ok) throw new Error(await r.text());
  }
}
