export async function checkAvailability(customShortUrl:string){
    const response = await fetch(`http://localhost:8080/api/create-url`);
    console.log(response)
    const data = await response.json();
    return data;
}