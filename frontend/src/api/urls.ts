export async function createShortUrl(longUrl:string, customShortUrl:string){
    const response = await fetch(`http://localhost:8080/api/create-short-url`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ longUrl, customShortUrl }),
    });
    console.log(response)
    const data = await response.json();
    return data;
}