import "bootstrap-sass";
import "bootstrap-select";
import "selectize";
import "notifyjs-browser";
//import "bootstrap-notify";
import { RdbApp } from "./rdb_app.js";

//$(function() {
    //new RdbApp();
//});     

$(window).on('load', function() {
    new RdbApp();
}); 
