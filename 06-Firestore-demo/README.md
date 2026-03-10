# Firestore Demo (modularized)

Example of Firestore application highlighting the practical use of addition and retrieval of information.

This version features centralized DB connection management to ensure atomic connections for each interaction with the DB. 
Please see GetFirebaseClient() in firebaseInit.go and its use in the corresponding handlers for details about its use.
Note the importance to close client connections following their use (as shown in handlers).

## Running demo

### Server application 

* Sign into a Firebase account using a Google account (https://console.firebase.google.com).
* Retrieve service account credentials to connect.
  * Create a new Firebase project
  * Click on the *Gear button* next to the 'Project Overview', and choose 'Users and permissions'
  * Select 'Service accounts', and click 'Create service account' (see https://firebase.google.com/docs/admin/setup?authuser=0#initialize-sdk)
  * Choose Go as programming language (to see the corresponding initialization), and click 'Generate new private key'.
    * This will generate a code and allow its download as a JSON file that should be *saved into your project directory* (i.e., not any subdirectory in your project). Use the filename 'demo-service-account.json' since this is referenced in the main function. Alternatively, adjust the filename accordingly. 
    * Note that this download only works once, so ensure to keep this file safe (otherwise you will need to create a new private key). However, it is important that this file does not end up in your git repository, since it contains project-specific credentials (it should be added to .gitignore)
  * Return to the main menu and choose 'Firestore database'. Create a database, selecting a data center location (preferably Europe), and choose Production rules as default security rules (since we are using the Golang API directly, not any third-party access; for more information about the security rules, see https://firebase.google.com/docs/rules/basics?authuser=0&hl=en). Once the DB instance is provisioned, you can continue with the demo.
* Open the Firestore-demo, and run the main file and ensure that the server is successfully started.
  * Note: Some of the dependencies in the import section need to be downloaded to run the Firebase client. If that is not done automatically, hover over one missing import and select "Sync dependencies ..." under IntelliJ, or, if using the command line, run `go get .` in the folder that contains the `main.go` file to retrieve the missing packages.

### Client application

* Open the firestore-client code example, and run the main file to explore the interaction with the server based on the provided GET and POST request methods.
* Alternatively, can invoke this server with any REST client (e.g., Postman) in the usual way.

To test it, send a POST request to the ``/messages`` endpoint with the following payload (body):

```
{"name": "Jon", 
 "age": 25, 
 "Active": true}
```

Review the returned document ID (body of the response). 

Example: 

``28o0yskACl4ALmW7auNI``

You can then use that ID to retrieve the content by appending it to the URL.

Example: If the returned ID is `28o0yskACl4ALmW7auNI`, you can send a GET request to the URL `http://localhost:8080/messages/28o0yskACl4ALmW7auNI`.

## Exploration

* Modify the client main file to selectively GET or POST information. Observe the handling and interaction with Firestore on the server side (Firestore-demo). Inject the retrieved ID into the client to retrieve specific information (or alternatively all information).
* Modify the client main file to post and retrieve different data structures (e.g., primitive, struct, collection).
* Use a generic REST client to invoke the server as described above.
* Implement DELETE functionality, as well as potentially PUT or PATCH features.

