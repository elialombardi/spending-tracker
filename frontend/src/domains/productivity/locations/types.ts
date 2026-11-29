export interface Location {
  id: number;
  title: string;
  tags: string[];
  url?: string;
  lat: number;
  lng: number;
  description?: string;
}

export type LocationPayload = Omit<Location, "id">;
