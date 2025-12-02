export interface Book {
  id: string;
  title: string;
  author?: string; // Author might be missing in new mapper
  cover: string;   // Changed from cover_image to cover
  txt?: string;
  synopsis?: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total_pages: number;
  current_page: number;
}

export interface SearchResponse<T> {
  data: T[];
  execution_time: number;
}

export interface BookDetailResponse {
  book: Book;
  recommendations: Book[];
}

export interface PCAMatch {
  filename: string;
  image_url: string;
  distance: number;
}

export interface LSAMatch {
  book_id: string;
  title: string;
  cover: string;
  similarity: number;
}

export interface LSAResponse {
  matches: LSAMatch[];
}