<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The data of `contact.erased` (ADR 0021): the person's keys, so the receiver erases its own copies
*/
class ContactErasedWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactErasedWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactErasedWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactErasedWebhookData {
        return new ContactErasedWebhookData();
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the contactId property value. The erased Contact's id, which points at nothing any more; null when no Contact matched
     * @return EntityId|null
    */
    public function getContactId(): ?EntityId {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the emailHash property value. SHA-256 (hex) of the lowercased email address; null when there was none
     * @return ContactErasedWebhookData_emailHash|null
    */
    public function getEmailHash(): ?ContactErasedWebhookData_emailHash {
        $val = $this->getBackingStore()->get('emailHash');
        if (is_null($val) || $val instanceof ContactErasedWebhookData_emailHash) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailHash'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'emailHash' => fn(ParseNode $n) => $o->setEmailHash($n->getObjectValue([ContactErasedWebhookData_emailHash::class, 'createFromDiscriminatorValue'])),
            'identifierKind' => fn(ParseNode $n) => $o->setIdentifierKind($n->getEnumValue(ErasureIdentifierKind::class)),
            'phoneHash' => fn(ParseNode $n) => $o->setPhoneHash($n->getObjectValue([ContactErasedWebhookData_phoneHash::class, 'createFromDiscriminatorValue'])),
            'requesterId' => fn(ParseNode $n) => $o->setRequesterId($n->getStringValue()),
            'requesterKind' => fn(ParseNode $n) => $o->setRequesterKind($n->getEnumValue(ErasureRequesterKind::class)),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getStringValue()),
            'visitors' => fn(ParseNode $n) => $o->setVisitors($n->getCollectionOfObjectValues([ErasedVisitor::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the identifierKind property value. What the request named the person by
     * @return ErasureIdentifierKind|null
    */
    public function getIdentifierKind(): ?ErasureIdentifierKind {
        $val = $this->getBackingStore()->get('identifierKind');
        if (is_null($val) || $val instanceof ErasureIdentifierKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'identifierKind'");
    }

    /**
     * Gets the phoneHash property value. SHA-256 (hex) of the phone number; null when there was none
     * @return ContactErasedWebhookData_phoneHash|null
    */
    public function getPhoneHash(): ?ContactErasedWebhookData_phoneHash {
        $val = $this->getBackingStore()->get('phoneHash');
        if (is_null($val) || $val instanceof ContactErasedWebhookData_phoneHash) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phoneHash'");
    }

    /**
     * Gets the requesterId property value. The User or API token that requested it
     * @return string|null
    */
    public function getRequesterId(): ?string {
        $val = $this->getBackingStore()->get('requesterId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'requesterId'");
    }

    /**
     * Gets the requesterKind property value. Who requested the Erasure
     * @return ErasureRequesterKind|null
    */
    public function getRequesterKind(): ?ErasureRequesterKind {
        $val = $this->getBackingStore()->get('requesterKind');
        if (is_null($val) || $val instanceof ErasureRequesterKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'requesterKind'");
    }

    /**
     * Gets the subjectId property value. The erased Contact's subject id, or its id when it had none
     * @return string|null
    */
    public function getSubjectId(): ?string {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Gets the visitors property value. The anonymous devices erased with the person, each with the namespace its id is in
     * @return array<ErasedVisitor>|null
    */
    public function getVisitors(): ?array {
        $val = $this->getBackingStore()->get('visitors');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ErasedVisitor::class);
            /** @var array<ErasedVisitor>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitors'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeObjectValue('emailHash', $this->getEmailHash());
        $writer->writeEnumValue('identifierKind', $this->getIdentifierKind());
        $writer->writeObjectValue('phoneHash', $this->getPhoneHash());
        $writer->writeStringValue('requesterId', $this->getRequesterId());
        $writer->writeEnumValue('requesterKind', $this->getRequesterKind());
        $writer->writeStringValue('subjectId', $this->getSubjectId());
        $writer->writeCollectionOfObjectValues('visitors', $this->getVisitors());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the contactId property value. The erased Contact's id, which points at nothing any more; null when no Contact matched
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the emailHash property value. SHA-256 (hex) of the lowercased email address; null when there was none
     * @param ContactErasedWebhookData_emailHash|null $value Value to set for the emailHash property.
    */
    public function setEmailHash(?ContactErasedWebhookData_emailHash $value): void {
        $this->getBackingStore()->set('emailHash', $value);
    }

    /**
     * Sets the identifierKind property value. What the request named the person by
     * @param ErasureIdentifierKind|null $value Value to set for the identifierKind property.
    */
    public function setIdentifierKind(?ErasureIdentifierKind $value): void {
        $this->getBackingStore()->set('identifierKind', $value);
    }

    /**
     * Sets the phoneHash property value. SHA-256 (hex) of the phone number; null when there was none
     * @param ContactErasedWebhookData_phoneHash|null $value Value to set for the phoneHash property.
    */
    public function setPhoneHash(?ContactErasedWebhookData_phoneHash $value): void {
        $this->getBackingStore()->set('phoneHash', $value);
    }

    /**
     * Sets the requesterId property value. The User or API token that requested it
     * @param string|null $value Value to set for the requesterId property.
    */
    public function setRequesterId(?string $value): void {
        $this->getBackingStore()->set('requesterId', $value);
    }

    /**
     * Sets the requesterKind property value. Who requested the Erasure
     * @param ErasureRequesterKind|null $value Value to set for the requesterKind property.
    */
    public function setRequesterKind(?ErasureRequesterKind $value): void {
        $this->getBackingStore()->set('requesterKind', $value);
    }

    /**
     * Sets the subjectId property value. The erased Contact's subject id, or its id when it had none
     * @param string|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?string $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

    /**
     * Sets the visitors property value. The anonymous devices erased with the person, each with the namespace its id is in
     * @param array<ErasedVisitor>|null $value Value to set for the visitors property.
    */
    public function setVisitors(?array $value): void {
        $this->getBackingStore()->set('visitors', $value);
    }

}
