import cv2
import numpy as np
import io
from fastapi import FastAPI, UploadFile, File, HTTPException
from fastapi.responses import Response

app = FastAPI(title="OpenCV Image Processing Service")


def process_image_to_grayscale(image_bytes: bytes) -> bytes:
    """Convert image to grayscale."""
    # Decode image from bytes
    nparr = np.frombuffer(image_bytes, np.uint8)
    img = cv2.imdecode(nparr, cv2.IMREAD_COLOR)

    if img is None:
        raise ValueError("Failed to decode image")

    # Convert to grayscale
    gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)

    # Encode back to JPEG
    success, encoded = cv2.imencode('.jpg', gray)
    if not success:
        raise ValueError("Failed to encode image")

    return encoded.tobytes()


@app.post("/process")
async def process_image(image: UploadFile = File(...)):
    """Process uploaded image and return grayscale version."""
    # Read uploaded file
    contents = await image.read()

    if not contents:
        raise HTTPException(status_code=400, detail="Empty file")

    try:
        processed = process_image_to_grayscale(contents)
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))

    return Response(
        content=processed,
        media_type="image/jpeg",
        headers={"Content-Disposition": f"inline; filename=processed_{image.filename}"}
    )


@app.get("/health")
async def health_check():
    """Health check endpoint."""
    return {"status": "ok", "service": "opencv-service"}


# CLI support for backwards compatibility
if __name__ == "__main__":
    import sys
    import os

    # If arguments provided, run in CLI mode
    if len(sys.argv) >= 3:
        input_path = sys.argv[1]
        output_path = sys.argv[2]

        if not os.path.isfile(input_path):
            print(f"Error: file '{input_path}' not found.")
            sys.exit(1)

        img = cv2.imread(input_path)
        if img is None:
            print(f"Error: could not load image '{input_path}'.")
            sys.exit(1)

        gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)

        if os.path.isdir(output_path):
            input_filename = os.path.basename(input_path)
            name, ext = os.path.splitext(input_filename)
            output_path = os.path.join(output_path, f"{name}_gray{ext}")

        output_dir = os.path.dirname(output_path)
        if output_dir and not os.path.exists(output_dir):
            os.makedirs(output_dir, exist_ok=True)

        cv2.imwrite(output_path, gray)
        print(f"Saved: {output_path}")
    else:
        # Run as HTTP server
        import uvicorn
        uvicorn.run(app, host="0.0.0.0", port=5000)
