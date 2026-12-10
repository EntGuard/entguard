export class ApiError {
    constructor(public status: number, public message: string) { }

    toString(): string {
        return this.message;
    }
}
