import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface TemperatureReading {
  Value: number;
  Timestamp: string;
}

export interface Device {
  ID: string;
  IsActive: boolean;
}

@Injectable({
  providedIn: 'root',
})
export class TelemetryService {
  private apiUrl = 'http://localhost:8080/api';

  constructor(private http: HttpClient) {}

  getDevice(deviceId: string): Observable<Device> {
    return this.http.get<Device>(`${this.apiUrl}/devices/${deviceId}`);
  }

  getDeviceTemperatures(deviceId: string): Observable<TemperatureReading[]> {
    return this.http.get<TemperatureReading[]>(`${this.apiUrl}/devices/${deviceId}/temperatures`);
  }
}
