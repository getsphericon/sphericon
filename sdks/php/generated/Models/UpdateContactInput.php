<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field.
*/
class UpdateContactInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateContactInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateContactInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateContactInput {
        return new UpdateContactInput();
    }

    /**
     * Gets the avatar property value. https URL of the contact's photo
     * @return ImageUrl|null
    */
    public function getAvatar(): ?ImageUrl {
        $val = $this->getBackingStore()->get('avatar');
        if (is_null($val) || $val instanceof ImageUrl) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'avatar'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the birthday property value. Date of birth
     * @return UpdateContactInput_birthday|null
    */
    public function getBirthday(): ?UpdateContactInput_birthday {
        $val = $this->getBackingStore()->get('birthday');
        if (is_null($val) || $val instanceof UpdateContactInput_birthday) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthday'");
    }

    /**
     * Gets the city property value. City
     * @return ContactCity|null
    */
    public function getCity(): ?ContactCity {
        $val = $this->getBackingStore()->get('city');
        if (is_null($val) || $val instanceof ContactCity) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'city'");
    }

    /**
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return CountryCode|null
    */
    public function getCountry(): ?CountryCode {
        $val = $this->getBackingStore()->get('country');
        if (is_null($val) || $val instanceof CountryCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'country'");
    }

    /**
     * Gets the customFields property value. Typed custom field values keyed by the field's machine key. A new key's first value sets thefield's type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
     * @return JsonObject|null
    */
    public function getCustomFields(): ?JsonObject {
        $val = $this->getBackingStore()->get('customFields');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFields'");
    }

    /**
     * Gets the email property value. Email address — an alias key
     * @return EmailAddress|null
    */
    public function getEmail(): ?EmailAddress {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof EmailAddress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'avatar' => fn(ParseNode $n) => $o->setAvatar($n->getObjectValue([ImageUrl::class, 'createFromDiscriminatorValue'])),
            'birthday' => fn(ParseNode $n) => $o->setBirthday($n->getObjectValue([UpdateContactInput_birthday::class, 'createFromDiscriminatorValue'])),
            'city' => fn(ParseNode $n) => $o->setCity($n->getObjectValue([ContactCity::class, 'createFromDiscriminatorValue'])),
            'country' => fn(ParseNode $n) => $o->setCountry($n->getObjectValue([CountryCode::class, 'createFromDiscriminatorValue'])),
            'customFields' => fn(ParseNode $n) => $o->setCustomFields($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'firstName' => fn(ParseNode $n) => $o->setFirstName($n->getObjectValue([UpdateContactInput_firstName::class, 'createFromDiscriminatorValue'])),
            'lastName' => fn(ParseNode $n) => $o->setLastName($n->getObjectValue([UpdateContactInput_lastName::class, 'createFromDiscriminatorValue'])),
            'locale' => fn(ParseNode $n) => $o->setLocale($n->getObjectValue([LocaleTag::class, 'createFromDiscriminatorValue'])),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([UpdateContactInput_phone::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getObjectValue([UpdateContactInput_subjectId::class, 'createFromDiscriminatorValue'])),
            'timeZone' => fn(ParseNode $n) => $o->setTimeZone($n->getObjectValue([TimeZoneName::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the firstName property value. First name
     * @return UpdateContactInput_firstName|null
    */
    public function getFirstName(): ?UpdateContactInput_firstName {
        $val = $this->getBackingStore()->get('firstName');
        if (is_null($val) || $val instanceof UpdateContactInput_firstName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'firstName'");
    }

    /**
     * Gets the lastName property value. Last name
     * @return UpdateContactInput_lastName|null
    */
    public function getLastName(): ?UpdateContactInput_lastName {
        $val = $this->getBackingStore()->get('lastName');
        if (is_null($val) || $val instanceof UpdateContactInput_lastName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastName'");
    }

    /**
     * Gets the locale property value. BCP 47 language tag of the language the contact reads in
     * @return LocaleTag|null
    */
    public function getLocale(): ?LocaleTag {
        $val = $this->getBackingStore()->get('locale');
        if (is_null($val) || $val instanceof LocaleTag) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'locale'");
    }

    /**
     * Gets the phone property value. Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
     * @return UpdateContactInput_phone|null
    */
    public function getPhone(): ?UpdateContactInput_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof UpdateContactInput_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the subjectId property value. The customer's own user id — an alias key
     * @return UpdateContactInput_subjectId|null
    */
    public function getSubjectId(): ?UpdateContactInput_subjectId {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || $val instanceof UpdateContactInput_subjectId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Gets the timeZone property value. IANA time zone identifier
     * @return TimeZoneName|null
    */
    public function getTimeZone(): ?TimeZoneName {
        $val = $this->getBackingStore()->get('timeZone');
        if (is_null($val) || $val instanceof TimeZoneName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timeZone'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('avatar', $this->getAvatar());
        $writer->writeObjectValue('birthday', $this->getBirthday());
        $writer->writeObjectValue('city', $this->getCity());
        $writer->writeObjectValue('country', $this->getCountry());
        $writer->writeObjectValue('customFields', $this->getCustomFields());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('firstName', $this->getFirstName());
        $writer->writeObjectValue('lastName', $this->getLastName());
        $writer->writeObjectValue('locale', $this->getLocale());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeObjectValue('subjectId', $this->getSubjectId());
        $writer->writeObjectValue('timeZone', $this->getTimeZone());
    }

    /**
     * Sets the avatar property value. https URL of the contact's photo
     * @param ImageUrl|null $value Value to set for the avatar property.
    */
    public function setAvatar(?ImageUrl $value): void {
        $this->getBackingStore()->set('avatar', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the birthday property value. Date of birth
     * @param UpdateContactInput_birthday|null $value Value to set for the birthday property.
    */
    public function setBirthday(?UpdateContactInput_birthday $value): void {
        $this->getBackingStore()->set('birthday', $value);
    }

    /**
     * Sets the city property value. City
     * @param ContactCity|null $value Value to set for the city property.
    */
    public function setCity(?ContactCity $value): void {
        $this->getBackingStore()->set('city', $value);
    }

    /**
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param CountryCode|null $value Value to set for the country property.
    */
    public function setCountry(?CountryCode $value): void {
        $this->getBackingStore()->set('country', $value);
    }

    /**
     * Sets the customFields property value. Typed custom field values keyed by the field's machine key. A new key's first value sets thefield's type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
     * @param JsonObject|null $value Value to set for the customFields property.
    */
    public function setCustomFields(?JsonObject $value): void {
        $this->getBackingStore()->set('customFields', $value);
    }

    /**
     * Sets the email property value. Email address — an alias key
     * @param EmailAddress|null $value Value to set for the email property.
    */
    public function setEmail(?EmailAddress $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the firstName property value. First name
     * @param UpdateContactInput_firstName|null $value Value to set for the firstName property.
    */
    public function setFirstName(?UpdateContactInput_firstName $value): void {
        $this->getBackingStore()->set('firstName', $value);
    }

    /**
     * Sets the lastName property value. Last name
     * @param UpdateContactInput_lastName|null $value Value to set for the lastName property.
    */
    public function setLastName(?UpdateContactInput_lastName $value): void {
        $this->getBackingStore()->set('lastName', $value);
    }

    /**
     * Sets the locale property value. BCP 47 language tag of the language the contact reads in
     * @param LocaleTag|null $value Value to set for the locale property.
    */
    public function setLocale(?LocaleTag $value): void {
        $this->getBackingStore()->set('locale', $value);
    }

    /**
     * Sets the phone property value. Phone number — an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact's `country`; one that does not parse is refused on `phone`
     * @param UpdateContactInput_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?UpdateContactInput_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the subjectId property value. The customer's own user id — an alias key
     * @param UpdateContactInput_subjectId|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?UpdateContactInput_subjectId $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param TimeZoneName|null $value Value to set for the timeZone property.
    */
    public function setTimeZone(?TimeZoneName $value): void {
        $this->getBackingStore()->set('timeZone', $value);
    }

}
