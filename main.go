// main package for the Go application
package main

//import "fmt" for printing output
//"net/http" for handling HTTP requests
//"timr" for timing operations
import (
	"fmt"
	"net/http"
	"time"

)

//main function is the entry point of application
func main(){
	//list of Urls for checking if they are valid or not using concurrent requests
	urls := []string{
	"https://youtube.com",
	"https://fake-site-49.xyz",
	"https://fake-site-42.xyz",
	"https://canva.com",
	"https://intel.com",
	"https://fake-site-20.xyz",
	"https://fake-site-43.xyz",
	"https://fake-site-23.xyz",
	"https://coursera.org",
	"https://fake-site-10.xyz",
	"https://fake-site-41.xyz",
	"https://fake-site-19.xyz",
	"https://udemy.com",
	"https://nginx.com",
	"https://fake-site-40.xyz",
	"https://fake-site-4.xyz",
	"https://bitbucket.org",
	"https://openai.com",
	"https://amd.com",
	"https://fake-site-34.xyz",
	"https://fake-site-48.xyz",
	"https://nytimes.com",
	"https://tesla.com",
	"https://openstreetmap.org",
	"https://fake-site-38.xyz",
	"https://cnn.com",
	"https://instagram.com",
	"https://nvidia.com",
	"https://fake-site-46.xyz",
	"https://microsoft.com",
	"https://linkedin.com",
	"https://who.int",
	"https://fake-site-1.xyz",
	"https://reddit.com",
	"https://fake-site-25.xyz",
	"https://oracle.com",
	"https://quora.com",
	"https://fake-site-9.xyz",
	"https://fake-site-12.xyz",
	"https://fake-site-5.xyz",
	"https://fake-site-2.xyz",
	"https://fake-site-14.xyz",
	"https://fake-site-8.xyz",
	"https://stackoverflow.com",
	"https://facebook.com",
	"https://fake-site-15.xyz",
	"https://tiktok.com",
	"https://fake-site-33.xyz",
	"https://mozilla.org",
	"https://fake-site-44.xyz",
	"https://fake-site-26.xyz",
	"https://adobe.com",
	"https://fake-site-35.xyz",
	"https://fake-site-30.xyz",
	"https://fake-site-29.xyz",
	"https://fake-site-21.xyz",
	"https://fake-site-36.xyz",
	"https://netflix.com",
	"https://fake-site-16.xyz",
	"https://apple.com",
	"https://spotify.com",
	"https://salesforce.com",
	"https://github.com",
	"https://fake-site-28.xyz",
	"https://zoom.us",
	"https://fake-site-7.xyz",
	"https://fake-site-39.xyz",
	"https://fake-site-27.xyz",
	"https://cloudflare.com",
	"https://fake-site-50.xyz",
	"https://fake-site-45.xyz",
	"https://fake-site-31.xyz",
	"https://airbnb.com",
	"https://bbc.com",
	"https://ibm.com",
	"https://fake-site-11.xyz",
	"https://fake-site-37.xyz",
	"https://amazon.com",
	"https://uber.com",
	"https://dropbox.com",
	"https://fake-site-47.xyz",
	"https://gitlab.com",
	"https://wikipedia.org",
	"https://fake-site-22.xyz",
	"https://fake-site-3.xyz",
	"https://fake-site-17.xyz",
	"https://khanacademy.org",
	"https://fake-site-24.xyz",
	"https://fake-site-18.xyz",
	"https://medium.com",
	"https://fake-site-32.xyz",
	"https://fake-site-6.xyz",
	"https://cdc.gov",
	"https://docker.com",
	"https://google.com",
	"https://figma.com",
	"https://fake-site-13.xyz",
	"https://paypal.com",
	"https://twitter.com",
}

	// create a channel to recieve results from multiple go routines
	results := make(chan string)

	// create a go routine for each url to check if it is valid or not
	for _,url := range urls {
		go checkUrl(url,results)

	}

	//collect the results from the channel from each go rouitine
	for i :=0; i<len(urls); i++ {
		fmt.Println(<-results)	
	}
}

//checkUrl function checks if the given url is valid or not

func checkUrl(url string, ch chan<-string){
	client := http.Client{
		Timeout : 2* time.Second,

	}
	
	// make a GET request to the url
	// if the request fails, send a message to the channel indicating the url is down
	// if the request is successful, send a message to the channel indicating the url is up

	resp, err := client.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("[✘] %s is DOWN (%s)", url, err)
		return
	}
	ch <- fmt.Sprintf("[✓] %s is UP (Status Code: %d)", url, resp.StatusCode)
}