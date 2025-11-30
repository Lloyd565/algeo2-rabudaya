import React from 'react';
import { AlertCircle } from 'lucide-react';
import '../styles/ErrorMessage.css';

interface ErrorMessageProps {
  message: string;
}

const ErrorMessage: React.FC<ErrorMessageProps> = ({ message }) => {
  return (
    <div className="error-container">
      <AlertCircle className="error-icon" size={24} />
      <p className="error-text">{message}</p>
    </div>
  );
};

export default ErrorMessage;
