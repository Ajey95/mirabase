from mirabase import Mirabase, MirabaseError


def client(credentials: dict) -> Mirabase:
    key = credentials.get("api_key")
    address = credentials.get("base_url", "https://api.mirabase.io")
    # Never fall back to a key or endpoint inherited from the plugin daemon.
    if not isinstance(key, str) or not key.strip() or not isinstance(address, str) or not address.strip():
        raise ValueError("Supply a Mirabase API key and base URL.")
    return Mirabase(api_key=key.strip(), base_url=address.strip(), timeout=20, max_retries=0)


def explain(error: MirabaseError) -> str:
    # Upstream messages may quote private document text or request headers.
    if error.code == "space_required":
        return "Select a Space in this Dify tool node. This Mirabase key has no default Space."
    return {
        0: "Cannot connect to Mirabase. Check the base URL, network and API key format.",
        401: "Mirabase rejected the API key. Check or replace it.",
        403: "The Mirabase key lacks permission for this operation.",
        404: "Mirabase could not find the resource. Check the base URL, Space and path.",
        429: "Mirabase rate limit reached. Try again later.",
    }.get(error.status, f"Mirabase request failed (HTTP {error.status}). Check the server and tool inputs.")
