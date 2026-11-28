import { IsString, IsDateString, IsObject, IsNumber } from 'class-validator';

export class CreateWeatherLogDto {
  @IsString()
  locationId!: string;

  @IsDateString()
  collectedAt!: string;

  @IsObject()
  metrics!: {
    temperature: number;
    apparent_temperature: number;
    humidity: number;
    wind_speed: number;
    rain: number;
    precipitation_probability: number;
    visibility: number;
  };

  @IsString()
  type!: 'observed' | 'forecast';

  @IsNumber()
  condition!: number;

  @IsString()
  source!: string;
}
