import axios from "axios";
import type {
  Book,
  BookDetailResponse,
  PaginatedResponse,
  SearchResponse,
  PCAMatch,
  LSAResponse,
} from "../types";

const API_URL =
  import.meta.env.VITE_API_URL || "http://103.179.56.132:8080/api";

const api = axios.create({
  baseURL: API_URL,
});

export const getBooks = async (
  page: number = 1,
  limit: number = 20
): Promise<PaginatedResponse<Book>> => {
  const response = await api.get(`/books?page=${page}&page_size=${limit}`);
  return response.data;
};

export const getBookDetail = async (
  id: string
): Promise<BookDetailResponse> => {
  const response = await api.get(`/books/${id}`);
  return response.data;
};

export const searchByTitle = async (
  query: string
): Promise<SearchResponse<Book>> => {
  const response = await api.get(`/search/title?q=${query}`);
  return response.data;
};

export const searchByImage = async (
  image: File,
  threshold: number
): Promise<SearchResponse<Book>> => {
  const formData = new FormData();
  formData.append("image", image);
  formData.append("threshold", threshold.toString());

  const response = await api.post("/search/image", formData, {
    headers: {
      "Content-Type": "multipart/form-data",
    },
  });
  return response.data;
};

export const searchByDocument = async (
  document: File
): Promise<SearchResponse<Book>> => {
  const formData = new FormData();
  formData.append("document", document);

  const response = await api.post("/search/document", formData, {
    headers: {
      "Content-Type": "multipart/form-data",
    },
  });
  return response.data;
};

export interface PCAResponse {
  matches: PCAMatch[];
}

export const searchSimilarImages = async (
  image: File,
  topK: number = 20
): Promise<SearchResponse<Book>> => {
  const formData = new FormData();
  formData.append("image", image);
  formData.append("top_k", topK.toString());

  const response = await api.post("/pca", formData, {
    headers: {
      "Content-Type": "multipart/form-data",
    },
  });
  return response.data;
};

export const queryLSAByBookID = async (
  bookId: string,
  topK: number = 20
): Promise<LSAResponse> => {
  const response = await api.get(`/lsa/query?book_id=${bookId}&top_k=${topK}`);
  return response.data;
};

export const queryLSAByDocument = async (
  document: File,
  topK: number = 20
): Promise<LSAResponse> => {
  const formData = new FormData();
  formData.append("document", document);
  formData.append("top_k", topK.toString());

  const response = await api.post("/lsa/document", formData, {
    headers: {
      "Content-Type": "multipart/form-data",
    },
  });
  return response.data;
};
