import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClientModule } from '@angular/common/http';
import { VehicleService, Vehicle } from './vehicle.service';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule, HttpClientModule],
  providers: [VehicleService],
  templateUrl: './app.component.html',
  styleUrls: ['./app.component.css']
})
export class AppComponent implements OnInit {
  vehicles: Vehicle[] = [];
  newVehicle: Vehicle = { name: '', status: 'Active', altitude: 0, propulsionLevel: 0 };

  constructor(private vehicleService: VehicleService) {}

  ngOnInit() {
    this.loadVehicles();
  }

  loadVehicles() {
    this.vehicleService.getVehicles().subscribe(data => this.vehicles = data);
  }

  addVehicle() {
    if (this.newVehicle.name) {
      this.vehicleService.addVehicle(this.newVehicle).subscribe(() => {
        this.loadVehicles();
        this.newVehicle = { name: '', status: 'Active', altitude: 0, propulsionLevel: 0 };
      });
    }
  }

  deleteVehicle(id: string) {
    this.vehicleService.deleteVehicle(id).subscribe(() => this.loadVehicles());
  }
}
