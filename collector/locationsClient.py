from config import API_BASE_URL, LOCATIONS_ENDPOINT

import requests
import time

def fetch_locations(retries=5, delay=3):

    url = (
        f"{API_BASE_URL.rstrip('/')}/"
        f"{LOCATIONS_ENDPOINT.lstrip('/')}"
    )

    print(f"[Collector] Backend URL: {url}")

    for attempt in range(1, retries + 1):

        try:
            print(
                f"[Collector] Connecting to backend "
                f"({attempt}/{retries})..."
            )

            response = requests.get(
                url,
                timeout=10
            )

            response.raise_for_status()

            locations = response.json()

            print(
                f"[Collector] Successfully retrieved "
                f"{len(locations) if isinstance(locations, list) else 'locations'}"
            )

            return locations

        except requests.exceptions.RequestException as error:

            print(
                f"[Collector] Connection failed: "
                f"{type(error).__name__}: {error}"
            )

        except ValueError as error:

            print(f"[Collector] Invalid response JSON: {error}")
            raise

        if attempt < retries:
            time.sleep(delay)

    raise RuntimeError(
        f"Backend unavailable after {retries} attempts: {url}"
    )
