<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Contact resource
*/
class ContactResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactResource {
        return new ContactResource();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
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
     * @return ContactResource_birthday|null
    */
    public function getBirthday(): ?ContactResource_birthday {
        $val = $this->getBackingStore()->get('birthday');
        if (is_null($val) || $val instanceof ContactResource_birthday) {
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
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the customFields property value. Typed custom field values keyed by the field's machine key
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
     * Gets the email property value. Email address — an alias key. May be null for anonymous contacts.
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
            'birthday' => fn(ParseNode $n) => $o->setBirthday($n->getObjectValue([ContactResource_birthday::class, 'createFromDiscriminatorValue'])),
            'city' => fn(ParseNode $n) => $o->setCity($n->getObjectValue([ContactCity::class, 'createFromDiscriminatorValue'])),
            'country' => fn(ParseNode $n) => $o->setCountry($n->getObjectValue([CountryCode::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'customFields' => fn(ParseNode $n) => $o->setCustomFields($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'firstName' => fn(ParseNode $n) => $o->setFirstName($n->getObjectValue([ContactResource_firstName::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'lastName' => fn(ParseNode $n) => $o->setLastName($n->getObjectValue([ContactResource_lastName::class, 'createFromDiscriminatorValue'])),
            'locale' => fn(ParseNode $n) => $o->setLocale($n->getObjectValue([LocaleTag::class, 'createFromDiscriminatorValue'])),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([ContactResource_phone::class, 'createFromDiscriminatorValue'])),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getObjectValue([ContactResource_subjectId::class, 'createFromDiscriminatorValue'])),
            'timeZone' => fn(ParseNode $n) => $o->setTimeZone($n->getObjectValue([TimeZoneName::class, 'createFromDiscriminatorValue'])),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the firstName property value. First name
     * @return ContactResource_firstName|null
    */
    public function getFirstName(): ?ContactResource_firstName {
        $val = $this->getBackingStore()->get('firstName');
        if (is_null($val) || $val instanceof ContactResource_firstName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'firstName'");
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the lastName property value. Last name
     * @return ContactResource_lastName|null
    */
    public function getLastName(): ?ContactResource_lastName {
        $val = $this->getBackingStore()->get('lastName');
        if (is_null($val) || $val instanceof ContactResource_lastName) {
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
     * Gets the phone property value. Phone number in E.164 (`+14155550100`) — an alias key. May be null.
     * @return ContactResource_phone|null
    */
    public function getPhone(): ?ContactResource_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof ContactResource_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the subjectId property value. The customer's own user id — an alias key. May be null.
     * @return ContactResource_subjectId|null
    */
    public function getSubjectId(): ?ContactResource_subjectId {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || $val instanceof ContactResource_subjectId) {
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
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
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
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('customFields', $this->getCustomFields());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('firstName', $this->getFirstName());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('lastName', $this->getLastName());
        $writer->writeObjectValue('locale', $this->getLocale());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('subjectId', $this->getSubjectId());
        $writer->writeObjectValue('timeZone', $this->getTimeZone());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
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
     * @param ContactResource_birthday|null $value Value to set for the birthday property.
    */
    public function setBirthday(?ContactResource_birthday $value): void {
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
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the customFields property value. Typed custom field values keyed by the field's machine key
     * @param JsonObject|null $value Value to set for the customFields property.
    */
    public function setCustomFields(?JsonObject $value): void {
        $this->getBackingStore()->set('customFields', $value);
    }

    /**
     * Sets the email property value. Email address — an alias key. May be null for anonymous contacts.
     * @param EmailAddress|null $value Value to set for the email property.
    */
    public function setEmail(?EmailAddress $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the firstName property value. First name
     * @param ContactResource_firstName|null $value Value to set for the firstName property.
    */
    public function setFirstName(?ContactResource_firstName $value): void {
        $this->getBackingStore()->set('firstName', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the lastName property value. Last name
     * @param ContactResource_lastName|null $value Value to set for the lastName property.
    */
    public function setLastName(?ContactResource_lastName $value): void {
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
     * Sets the phone property value. Phone number in E.164 (`+14155550100`) — an alias key. May be null.
     * @param ContactResource_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?ContactResource_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the subjectId property value. The customer's own user id — an alias key. May be null.
     * @param ContactResource_subjectId|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?ContactResource_subjectId $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param TimeZoneName|null $value Value to set for the timeZone property.
    */
    public function setTimeZone(?TimeZoneName $value): void {
        $this->getBackingStore()->set('timeZone', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
