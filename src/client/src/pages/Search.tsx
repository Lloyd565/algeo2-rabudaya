import React, { useState } from 'react';
import { searchByTitle, searchByDocument, searchSimilarImages } from '../services/api';
import type { Book, PCAMatch } from '../types';
import BookCard from '../components/BookCard';
import LoadingSpinner from '../components/LoadingSpinner';
import ErrorMessage from '../components/ErrorMessage';
import { Search, Image, FileText, Upload } from 'lucide-react';
import '../styles/Search.css';

type SearchTab = 'title' | 'image' | 'document';

const SearchPage: React.FC = () => {
  const [activeTab, setActiveTab] = useState<SearchTab>('title');
  const [results, setResults] = useState<Book[]>([]);
  const [pcaResults, setPcaResults] = useState<PCAMatch[]>([]);
  const [executionTime, setExecutionTime] = useState<number | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Title Search State
  const [titleQuery, setTitleQuery] = useState('');

  // Image Search State
  const [selectedImage, setSelectedImage] = useState<File | null>(null);

  // Document Search State
  const [selectedDocument, setSelectedDocument] = useState<File | null>(null);

  // Resize image to 200x300
  const resizeImage = (file: File): Promise<File> => {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = (e) => {
        const img = document.createElement('img');
        img.onload = () => {
          const canvas = document.createElement('canvas');
          canvas.width = 200;
          canvas.height = 300;
          const ctx = canvas.getContext('2d');
          if (!ctx) {
            reject(new Error('Could not get canvas context'));
            return;
          }
          
          // Draw image resized to 200x300
          ctx.drawImage(img, 0, 0, 200, 300);
          
          // Convert canvas to blob, then to file
          canvas.toBlob((blob) => {
            if (!blob) {
              reject(new Error('Could not create blob'));
              return;
            }
            const resizedFile = new File([blob], file.name, {
              type: file.type || 'image/jpeg',
              lastModified: Date.now(),
            });
            resolve(resizedFile);
          }, file.type || 'image/jpeg', 0.9);
        };
        img.onerror = () => reject(new Error('Failed to load image'));
        img.src = e.target?.result as string;
      };
      reader.onerror = () => reject(new Error('Failed to read file'));
      reader.readAsDataURL(file);
    });
  };

  const handleTitleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!titleQuery.trim()) return;
    
    setLoading(true);
    setError(null);
    try {
      const response = await searchByTitle(titleQuery);
      setResults(response.data || []);
      setPcaResults([]);
      setExecutionTime(response.execution_time);
    } catch (err) {
      setError('Search failed. Please try again.');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleImageSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedImage) return;

    setLoading(true);
    setError(null);
    try {
      // Resize image to 200x300 before sending
      const resizedImage = await resizeImage(selectedImage);
      const response = await searchSimilarImages(resizedImage, 20);
      setPcaResults(response.matches || []);
      setResults([]);
      setExecutionTime(null);
    } catch (err) {
      setError('Image search failed. Please try again.');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleDocumentSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedDocument) return;

    setLoading(true);
    setError(null);
    try {
      const response = await searchByDocument(selectedDocument);
      setResults(response.data || []);
      setPcaResults([]);
      setExecutionTime(response.execution_time);
    } catch (err) {
      setError('Document search failed. Please try again.');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container search-page">
      <h1 className="page-title">Search Books</h1>

      <div className="search-tabs">
        <button
          className={`tab-btn ${activeTab === 'title' ? 'active' : ''}`}
          onClick={() => setActiveTab('title')}
        >
          <Search size={18} /> Title
        </button>
        <button
          className={`tab-btn ${activeTab === 'image' ? 'active' : ''}`}
          onClick={() => setActiveTab('image')}
        >
          <Image size={18} /> Image
        </button>
        <button
          className={`tab-btn ${activeTab === 'document' ? 'active' : ''}`}
          onClick={() => setActiveTab('document')}
        >
          <FileText size={18} /> Document
        </button>
      </div>

      <div className="search-panel">
        {activeTab === 'title' && (
          <form onSubmit={handleTitleSearch} className="search-form">
            <input
              type="text"
              className="input search-input"
              placeholder="Enter book title..."
              value={titleQuery}
              onChange={(e) => setTitleQuery(e.target.value)}
            />
            <button type="submit" className="btn btn-primary">Search</button>
          </form>
        )}

        {activeTab === 'image' && (
          <form onSubmit={handleImageSearch} className="search-form vertical">
            <div className="file-upload">
              <label htmlFor="image-upload" className="file-label">
                <Upload size={24} />
                <span>{selectedImage ? selectedImage.name : 'Upload Image'}</span>
              </label>
              <input
                id="image-upload"
                type="file"
                accept=".jpg,.jpeg,.png"
                onChange={(e) => setSelectedImage(e.target.files?.[0] || null)}
                hidden
              />
            </div>
            <p className="helper-text">Upload an image to find the 20 closest matches.</p>
            <button type="submit" className="btn btn-primary" disabled={!selectedImage}>
              Search by Image
            </button>
          </form>
        )}

        {activeTab === 'document' && (
          <form onSubmit={handleDocumentSearch} className="search-form vertical">
            <div className="file-upload">
              <label htmlFor="doc-upload" className="file-label">
                <Upload size={24} />
                <span>{selectedDocument ? selectedDocument.name : 'Upload Document (.txt)'}</span>
              </label>
              <input
                id="doc-upload"
                type="file"
                accept=".txt"
                onChange={(e) => setSelectedDocument(e.target.files?.[0] || null)}
                hidden
              />
            </div>
            <button type="submit" className="btn btn-primary" disabled={!selectedDocument}>
              Search by Document
            </button>
          </form>
        )}
      </div>

      {loading && <LoadingSpinner />}
      {error && <ErrorMessage message={error} />}

      {!loading && !error && typeof executionTime === 'number' && (
        <div className="search-meta">
          <p>Found {activeTab === 'image' ? pcaResults.length : results.length} results in {executionTime.toFixed(4)} seconds.</p>
        </div>
      )}

      {!loading && !error && typeof executionTime === 'number' && 
       ((activeTab !== 'image' && results.length === 0) || 
        (activeTab === 'image' && pcaResults.length === 0)) && (
        <div className="no-results">
          <p>No results found. Try adjusting your search criteria.</p>
        </div>
      )}

      {!loading && !error && activeTab !== 'image' && results.length > 0 && (
        <div className="book-grid">
          {results.map((book) => (
            <BookCard key={book.id} book={book} />
          ))}
        </div>
      )}

      {!loading && !error && activeTab === 'image' && pcaResults.length > 0 && (
        <div className="book-grid">
          {pcaResults.map((match) => (
            <div key={match.filename} className="book-card">
              <img src={match.image_url} alt={match.filename} className="book-cover" />
              <div className="book-info">
                <h3>{match.filename}</h3>
                <p>Distance: {match.distance.toFixed(4)}</p>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default SearchPage;
