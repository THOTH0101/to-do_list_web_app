export { immutable } from './app-manifest-immutable.js';
export { prerendered } from './app-manifest-prerendered.js';

export const assets = [
	{"path":"robots.txt"}
];

export const routes = [
	{"id":"/","page":true,"endpoint":false},
	{"id":"/dashboard","page":true,"endpoint":false},
	{"id":"/login","page":true,"endpoint":false},
	{"id":"/signup","page":true,"endpoint":false}
];