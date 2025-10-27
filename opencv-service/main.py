import cv2
import sys
import os

def main():
    if len(sys.argv) < 3:
        print("Использование: python main.py <путь_исходного_фото> <путь_выходного_фото>")
        sys.exit(1)

    input_path = sys.argv[1]
    output_path = sys.argv[2]

    if not os.path.isfile(input_path):
        print(f"Ошибка: файл '{input_path}' не найден.")
        sys.exit(1)

    # Загружаем изображение
    img = cv2.imread(input_path)
    if img is None:
        print(f"Ошибка: не удалось загрузить изображение '{input_path}'.")
        sys.exit(1)

    # Преобразуем в чёрно-белое
    gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)

    # Если output_path - это директория, добавляем имя файла
    if os.path.isdir(output_path):
        input_filename = os.path.basename(input_path)
        name, ext = os.path.splitext(input_filename)
        output_path = os.path.join(output_path, f"{name}_gray{ext}")
    
    # Убедимся что директория существует
    output_dir = os.path.dirname(output_path)
    if output_dir and not os.path.exists(output_dir):
        os.makedirs(output_dir, exist_ok=True)

    # Сохраняем результат
    cv2.imwrite(output_path, gray)

    print(f"Сохранено: {output_path}")

if __name__ == "__main__":
    main()