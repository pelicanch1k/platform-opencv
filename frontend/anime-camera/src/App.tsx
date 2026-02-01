import { useState, useRef, useEffect } from 'react';
import { Camera, Upload, X, RefreshCw } from 'lucide-react';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export default function AnimeCameraApp() {
  const [stream, setStream] = useState<MediaStream | null>(null);
  const [capturedImage, setCapturedImage] = useState<Blob | null>(null);
  const [processedImage, setProcessedImage] = useState<string | null>(null);
  const [isProcessing, setIsProcessing] = useState(false);
  const [error, setError] = useState('');

  const videoRef = useRef<HTMLVideoElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  // Эффект для подключения стрима к видео
  useEffect(() => {
    if (stream && videoRef.current) {
      videoRef.current.srcObject = stream;
      videoRef.current.play().catch(err => {
        console.error('Video play error:', err);
        setError('Ошибка запуска видео');
      });
    }
  }, [stream]);

  // Запускаем камеру
  const startCamera = async () => {
    try {
      setError('');
      const mediaStream = await navigator.mediaDevices.getUserMedia({
        video: { 
          width: { ideal: 1280 },
          height: { ideal: 720 },
          facingMode: 'user'
        }
      });
      setStream(mediaStream);
    } catch (err) {
      setError('Не удалось получить доступ к камере. Проверьте разрешения.');
      console.error('Camera error:', err);
    }
  };

  // Останавливаем камеру
  const stopCamera = () => {
    if (stream) {
      stream.getTracks().forEach(track => track.stop());
      setStream(null);
    }
  };

  // Делаем снимок
  const capturePhoto = () => {
    const canvas = canvasRef.current;
    const video = videoRef.current;
    
    if (canvas && video && video.videoWidth > 0) {
      canvas.width = video.videoWidth;
      canvas.height = video.videoHeight;
      const ctx = canvas.getContext('2d');
      if (ctx) {
        ctx.drawImage(video, 0, 0);
        
        canvas.toBlob((blob) => {
          if (blob) {
            setCapturedImage(blob);
            setProcessedImage(null);
          }
        }, 'image/jpeg', 0.95);
      }
    } else {
      setError('Видео еще не загружено. Подождите немного.');
    }
  };

  // Отправляем фото на сервер и получаем обработанное
  const processPhoto = async () => {
    if (!capturedImage) return;

    setIsProcessing(true);
    setError('');

    try {
      const formData = new FormData();
      formData.append('image', capturedImage, `photo_${Date.now()}.jpg`);

      const response = await fetch(`${API_URL}/upload`, {
        method: 'POST',
        body: formData,
      });

      if (response.ok) {
        const blob = await response.blob();
        setProcessedImage(URL.createObjectURL(blob));
      } else {
        const errorData = await response.json();
        setError(`Ошибка обработки: ${errorData.error || 'Неизвестная ошибка'}`);
      }
    } catch (err) {
      setError('Не удалось подключиться к серверу. Убедитесь, что бэкенд запущен.');
      console.error('Processing error:', err);
    } finally {
      setIsProcessing(false);
    }
  };

  // Сброс и начало заново
  const reset = () => {
    setCapturedImage(null);
    setProcessedImage(null);
    setError('');
    startCamera();
  };

  // Очищаем ресурсы при размонтировании
  useEffect(() => {
    return () => {
      if (stream) {
        stream.getTracks().forEach(track => track.stop());
      }
      if (processedImage) {
        URL.revokeObjectURL(processedImage);
      }
    };
  }, [stream, processedImage]);

  return (
    <div className="min-h-screen bg-gradient-to-br from-purple-900 via-purple-800 to-indigo-900 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl p-8 max-w-5xl w-full">
        <h1 className="text-4xl font-bold text-center mb-2 bg-gradient-to-r from-purple-600 to-pink-600 bg-clip-text text-transparent">
          Anime Camera
        </h1>
        <p className="text-center text-gray-600 mb-8">
          Сделайте фото и превратите его в черно-белое изображение
        </p>

        {/* Область камеры/фото */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
          {/* Оригинал или камера */}
          <div className="relative bg-gray-900 rounded-xl overflow-hidden" style={{ aspectRatio: '16/9' }}>
            <div className="absolute top-2 left-2 bg-black bg-opacity-50 text-white px-3 py-1 rounded-full text-sm z-10">
              {stream && !capturedImage ? 'Камера' : 'Оригинал'}
            </div>
            
            {!stream && !capturedImage && (
              <div className="absolute inset-0 flex items-center justify-center">
                <p className="text-white text-lg">Камера выключена</p>
              </div>
            )}
            
            {stream && !capturedImage && (
              <video
                ref={videoRef}
                autoPlay
                playsInline
                muted
                className="w-full h-full object-cover"
              />
            )}

            {capturedImage && (
              <img
                src={URL.createObjectURL(capturedImage)}
                alt="Original"
                className="w-full h-full object-cover"
              />
            )}
          </div>

          {/* Обработанное фото */}
          <div className="relative bg-gray-900 rounded-xl overflow-hidden" style={{ aspectRatio: '16/9' }}>
            <div className="absolute top-2 left-2 bg-black bg-opacity-50 text-white px-3 py-1 rounded-full text-sm z-10">
              Результат
            </div>
            
            {!processedImage && !isProcessing && (
              <div className="absolute inset-0 flex items-center justify-center">
                <p className="text-white text-lg">Ожидание обработки</p>
              </div>
            )}

            {isProcessing && (
              <div className="absolute inset-0 flex flex-col items-center justify-center bg-gray-800">
                <RefreshCw className="animate-spin text-purple-400 mb-3" size={48} />
                <p className="text-white text-lg">Обработка...</p>
              </div>
            )}

            {processedImage && !isProcessing && (
              <img
                src={processedImage}
                alt="Processed"
                className="w-full h-full object-cover"
              />
            )}
          </div>
        </div>

        <canvas ref={canvasRef} className="hidden" />

        {/* Сообщения об ошибках */}
        {error && (
          <div className="mb-4 p-3 bg-red-100 border border-red-400 text-red-700 rounded-lg">
            {error}
          </div>
        )}

        {/* Кнопки управления */}
        <div className="flex gap-3 justify-center flex-wrap">
          {!stream && !capturedImage && (
            <button
              onClick={startCamera}
              className="flex items-center gap-2 px-6 py-3 bg-purple-600 text-white rounded-lg hover:bg-purple-700 transition font-semibold"
            >
              <Camera size={20} />
              Включить камеру
            </button>
          )}

          {stream && !capturedImage && (
            <>
              <button
                onClick={capturePhoto}
                className="flex items-center gap-2 px-6 py-3 bg-pink-600 text-white rounded-lg hover:bg-pink-700 transition font-semibold"
              >
                <Camera size={20} />
                Сделать фото
              </button>
              <button
                onClick={stopCamera}
                className="flex items-center gap-2 px-6 py-3 bg-gray-600 text-white rounded-lg hover:bg-gray-700 transition font-semibold"
              >
                <X size={20} />
                Выключить камеру
              </button>
            </>
          )}

          {capturedImage && !processedImage && (
            <>
              <button
                onClick={processPhoto}
                disabled={isProcessing}
                className="flex items-center gap-2 px-6 py-3 bg-green-600 text-white rounded-lg hover:bg-green-700 transition font-semibold disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <Upload size={20} />
                {isProcessing ? 'Обработка...' : 'Обработать фото'}
              </button>
              <button
                onClick={() => {
                  setCapturedImage(null);
                  startCamera();
                }}
                className="flex items-center gap-2 px-6 py-3 bg-gray-600 text-white rounded-lg hover:bg-gray-700 transition font-semibold"
              >
                <X size={20} />
                Переснять
              </button>
            </>
          )}

          {processedImage && (
            <>
              <button
                onClick={reset}
                className="flex items-center gap-2 px-6 py-3 bg-purple-600 text-white rounded-lg hover:bg-purple-700 transition font-semibold"
              >
                <RefreshCw size={20} />
                Сделать еще одно фото
              </button>
              <a
                href={processedImage}
                download="processed_photo.jpg"
                className="flex items-center gap-2 px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition font-semibold"
              >
                <Upload size={20} />
                Скачать результат
              </a>
            </>
          )}
        </div>

        {/* Подсказка для разработчика */}
        <div className="mt-6 p-4 bg-blue-50 border border-blue-200 rounded-lg">
          <p className="text-sm text-blue-800">
            <strong>Статус:</strong> {stream ? '🟢 Камера активна' : '🔴 Камера выключена'} | 
            {' '}{capturedImage ? '📸 Фото сделано' : '⏳ Ожидание снимка'} | 
            {' '}{processedImage ? '✅ Обработано' : '⏳ Ожидание обработки'}
          </p>
        </div>
      </div>
    </div>
  );
}