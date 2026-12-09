import {useState} from "react"
import {checkAvailability, createShortUrl} from "../api/urls"
export default function HomePage() {
    const [longUrl, setLongUrl] = useState<string>("");
    const [customShortUrl, setCustomShortUrl] = useState<string>("");
    const handleCheckAvailability=()=>{
        if(customShortUrl.length>3){
          checkAvailability(customShortUrl).then((data)=>{
            if(data.available){
              console.log(data);
              alert("Custom short URL is available");
            }else{
              alert("Custom short URL is not available");
            }
          })
        }else{
          alert("Custom short URL must be at least 4 characters long");
    }
  }

    const handleShortenUrl=()=>{
      console.log(longUrl, customShortUrl)
       if(longUrl.length>0 && customShortUrl.length>3){
        createShortUrl(longUrl, customShortUrl).then((data)=>{
          if(data.val){
            console.log(data);
            alert("Short URL created successfully");
          }else{
            alert("Error creating short URL");
          }
        })
      }else{
        alert("Please enter a valid long URL and custom short URL must be at least 4 characters long");
       }
  }

  return (
    <div className="flex min-h-screen items-center justify-center flex-col gap-4">
        <h1 className="text-3xl font-bold">HomePage</h1>
        <input onChange={e=>setLongUrl(e.target.value)} className="border border-gray-300 rounded py-2 px-4 focus:outline-none focus:ring-2 focus:ring-blue-500" type="text" name="text" placeholder="Enter URL" value={longUrl} />
        <input onChange={e=>setCustomShortUrl(e.target.value)} className="border border-gray-300 rounded py-2 px-4 focus:outline-none focus:ring-2 focus:ring-blue-500" type="text" name="text" placeholder="Enter custom short URL" value={customShortUrl} />
        <button onClick={() => {handleCheckAvailability()}} className="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">check availability</button>
        <button onClick={() => {handleShortenUrl()}} className="bg-green-500 hover:bg-green-700 text-white font-bold py-2 px-4 rounded">Shorten url</button>
    </div>
  )

}