export async function checkAvailability(customShortUrl:string){
    const response = await fetch(`http://localhost:8080/api/check-availability/${customShortUrl}`);
    const data = await response.json();
    return data;
}