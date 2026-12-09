export async function checkAvailability(customShortUrl:string){
    const response = await fetch(`http://localhost:8080/api/check-availability/${customShortUrl}`, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json',
        },
    });
    console.log(response)
    const data = await response.json();
    return data;
}

export async function createShortUrl(longUrl:string, customShortUrl:string){
    const response = await fetch(`http://localhost:8080/api/create-short-url`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ longUrl, customShortUrl }),
    });
    const data = await response.json();
    return data;
}