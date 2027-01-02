# plc rc project to-do list
- [x] send twilio sms msg using go 
- [x] get a little http server running to test webhook to detect text msg 
  properly validate webhook<br>
  https://www.twilio.com/docs/usage/api-security-reference-guide/webhook#validating-requests<br>
  https://www.twilio.com/docs/usage/webhooks/messaging-webhooks

- [x] if we want plc to be able to maybe auto generate report we will need to<br>
  get a go channel going and a background routine so it can do things at same time<br>
  as http server is listening for webhooks. 

- [x] get modbus or ethernet ip working with golang to comm with plc <br>
  -read and write data to plc
  https://github.com/simonvetter/modbus

- [ ] figure out go logging and creating rotating log files.
  https://github.com/natefinch/lumberjack<br>
  https://pkg.go.dev/log/slog@go1.27.5

- [ ] figure out a structure for reading and writing stuff in plc or requesting a graph.<br>
   will need to parse the body for whatever details we need
  - [ ] maybe make an allowed users list, maybe a command list of some sort<br>
  
- [ ] figure out how to upload file to aws s3 and get the url so url can be sent along to twilio.

- [ ] figure out charting or something cool to send<br>
    https://github.com/go-echarts/go-echarts<br>
    https://github.com/gonum/plot/wiki/Example-plots

- [ ] do up some unit tests

- [ ] after getting all the individual pieces going sweeten everything and make it do something cool

### low priority
- [ ] maybe some extra http security stuff for practice
- [ ] add email functionality?
- [ ] get working with docker? maybe also get it working on a pi
- [ ] Handle duplicate webhooks
    https://www.twilio.com/docs/usage/api-security-reference-guide/webhook#validating-requests
