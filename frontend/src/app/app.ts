import { Component, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { BaseChartDirective } from 'ng2-charts';
import { Chart, ChartConfiguration, ChartOptions, registerables } from 'chart.js';
import { TelemetryService, TemperatureReading, Device } from './telemetry';

Chart.register(...registerables);

import { ChangeDetectorRef } from '@angular/core';

@Component({
  selector: 'app-root',
  imports: [CommonModule, FormsModule, BaseChartDirective],
  templateUrl: './app.html',
  styleUrl: './app.css'
})
export class App implements OnInit {
  title = 'The Thing Dashboard';
  
  devices = ['dev-1', 'dev-2'];
  selectedDevice = 'dev-1';
  readings: TemperatureReading[] = [];
  deviceInfo: Device | null = null;
  isLoading = false;
  errorMessage = '';

  public lineChartData: ChartConfiguration<'line'>['data'] = {
    labels: [],
    datasets: [
      {
        data: [],
        label: 'Temperature (°C)',
        fill: true,
        tension: 0.4,
        borderColor: '#3b82f6', // Tailwind blue-500
        backgroundColor: 'rgba(59, 130, 246, 0.2)',
        pointBackgroundColor: '#2563eb',
      }
    ]
  };

  public lineChartOptions: ChartOptions<'line'> = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        display: true,
      }
    },
    scales: {
      y: {
        beginAtZero: false
      }
    }
  };

  constructor(
    private telemetryService: TelemetryService,
    private cdr: ChangeDetectorRef
  ) {}

  ngOnInit(): void {
    this.fetchData();
  }

  onDeviceChange(): void {
    this.fetchData();
  }

  fetchData(): void {
    this.isLoading = true;
    this.errorMessage = '';
    this.cdr.detectChanges();
    
    // First fetch the device metadata
    this.telemetryService.getDevice(this.selectedDevice).subscribe({
      next: (device) => {
        this.deviceInfo = device;
        // Then fetch its telemetry
        this.fetchTemperatures();
      },
      error: (err) => {
        console.error('Failed to fetch device:', err);
        this.errorMessage = err.error?.error || 'Failed to load device information';
        this.isLoading = false;
        this.cdr.detectChanges();
      }
    });
  }

  fetchTemperatures(): void {
    this.telemetryService.getDeviceTemperatures(this.selectedDevice).subscribe({
      next: (data) => {
        this.readings = data || [];
        this.updateChartData();
        this.isLoading = false;
        this.cdr.detectChanges();
      },
      error: (err) => {
        console.error('Failed to fetch readings:', err);
        this.errorMessage = err.error?.error || 'Failed to load telemetry data';
        this.isLoading = false;
        this.cdr.detectChanges();
      }
    });
  }

  updateChartData(): void {
    if (this.readings.length === 0) {
      this.lineChartData.labels = [];
      this.lineChartData.datasets[0].data = [];
      return;
    }

    // Sort by timestamp if needed, formatting dates
    const sorted = [...this.readings].sort((a, b) => 
      new Date(a.Timestamp).getTime() - new Date(b.Timestamp).getTime()
    );

    this.lineChartData.labels = sorted.map(r => new Date(r.Timestamp).toLocaleTimeString());
    this.lineChartData.datasets[0].data = sorted.map(r => r.Value);
    
    // Force chart update visually by creating a new reference
    this.lineChartData = { ...this.lineChartData };
  }
}

