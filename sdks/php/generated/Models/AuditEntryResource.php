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
 * One immutable Audit entry (Enterprise)
*/
class AuditEntryResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AuditEntryResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AuditEntryResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AuditEntryResource {
        return new AuditEntryResource();
    }

    /**
     * Gets the action property value. What was done
     * @return AuditAction|null
    */
    public function getAction(): ?AuditAction {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || $val instanceof AuditAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
    }

    /**
     * Gets the actor property value. Who did it
     * @return AuditActor|null
    */
    public function getActor(): ?AuditActor {
        $val = $this->getBackingStore()->get('actor');
        if (is_null($val) || $val instanceof AuditActor) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'actor'");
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
     * Gets the credential property value. What the actor acted with; null for the system, a staff member and work the server does for a User
     * @return AuditCredential|null
    */
    public function getCredential(): ?AuditCredential {
        $val = $this->getBackingStore()->get('credential');
        if (is_null($val) || $val instanceof AuditCredential) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'credential'");
    }

    /**
     * Gets the diff property value. Before/after of the changed fields; secrets appear as changed only
     * @return JsonObject|null
    */
    public function getDiff(): ?JsonObject {
        $val = $this->getBackingStore()->get('diff');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'diff'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'action' => fn(ParseNode $n) => $o->setAction($n->getEnumValue(AuditAction::class)),
            'actor' => fn(ParseNode $n) => $o->setActor($n->getObjectValue([AuditActor::class, 'createFromDiscriminatorValue'])),
            'credential' => fn(ParseNode $n) => $o->setCredential($n->getObjectValue([AuditCredential::class, 'createFromDiscriminatorValue'])),
            'diff' => fn(ParseNode $n) => $o->setDiff($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'ip' => fn(ParseNode $n) => $o->setIp($n->getObjectValue([AuditEntryResource_ip::class, 'createFromDiscriminatorValue'])),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getDateTimeValue()),
            'requestId' => fn(ParseNode $n) => $o->setRequestId($n->getObjectValue([AuditEntryResource_requestId::class, 'createFromDiscriminatorValue'])),
            'target' => fn(ParseNode $n) => $o->setTarget($n->getObjectValue([AuditTarget::class, 'createFromDiscriminatorValue'])),
            'userAgent' => fn(ParseNode $n) => $o->setUserAgent($n->getObjectValue([AuditEntryResource_userAgent::class, 'createFromDiscriminatorValue'])),
        ];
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
     * Gets the ip property value. Client address of the change
     * @return AuditEntryResource_ip|null
    */
    public function getIp(): ?AuditEntryResource_ip {
        $val = $this->getBackingStore()->get('ip');
        if (is_null($val) || $val instanceof AuditEntryResource_ip) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ip'");
    }

    /**
     * Gets the occurredAt property value. When the change happened
     * @return DateTime|null
    */
    public function getOccurredAt(): ?DateTime {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the requestId property value. Request id of the change
     * @return AuditEntryResource_requestId|null
    */
    public function getRequestId(): ?AuditEntryResource_requestId {
        $val = $this->getBackingStore()->get('requestId');
        if (is_null($val) || $val instanceof AuditEntryResource_requestId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'requestId'");
    }

    /**
     * Gets the target property value. What it was done to
     * @return AuditTarget|null
    */
    public function getTarget(): ?AuditTarget {
        $val = $this->getBackingStore()->get('target');
        if (is_null($val) || $val instanceof AuditTarget) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'target'");
    }

    /**
     * Gets the userAgent property value. Client user agent of the change
     * @return AuditEntryResource_userAgent|null
    */
    public function getUserAgent(): ?AuditEntryResource_userAgent {
        $val = $this->getBackingStore()->get('userAgent');
        if (is_null($val) || $val instanceof AuditEntryResource_userAgent) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'userAgent'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('action', $this->getAction());
        $writer->writeObjectValue('actor', $this->getActor());
        $writer->writeObjectValue('credential', $this->getCredential());
        $writer->writeObjectValue('diff', $this->getDiff());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('ip', $this->getIp());
        $writer->writeDateTimeValue('occurredAt', $this->getOccurredAt());
        $writer->writeObjectValue('requestId', $this->getRequestId());
        $writer->writeObjectValue('target', $this->getTarget());
        $writer->writeObjectValue('userAgent', $this->getUserAgent());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the action property value. What was done
     * @param AuditAction|null $value Value to set for the action property.
    */
    public function setAction(?AuditAction $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the actor property value. Who did it
     * @param AuditActor|null $value Value to set for the actor property.
    */
    public function setActor(?AuditActor $value): void {
        $this->getBackingStore()->set('actor', $value);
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
     * Sets the credential property value. What the actor acted with; null for the system, a staff member and work the server does for a User
     * @param AuditCredential|null $value Value to set for the credential property.
    */
    public function setCredential(?AuditCredential $value): void {
        $this->getBackingStore()->set('credential', $value);
    }

    /**
     * Sets the diff property value. Before/after of the changed fields; secrets appear as changed only
     * @param JsonObject|null $value Value to set for the diff property.
    */
    public function setDiff(?JsonObject $value): void {
        $this->getBackingStore()->set('diff', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the ip property value. Client address of the change
     * @param AuditEntryResource_ip|null $value Value to set for the ip property.
    */
    public function setIp(?AuditEntryResource_ip $value): void {
        $this->getBackingStore()->set('ip', $value);
    }

    /**
     * Sets the occurredAt property value. When the change happened
     * @param DateTime|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?DateTime $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the requestId property value. Request id of the change
     * @param AuditEntryResource_requestId|null $value Value to set for the requestId property.
    */
    public function setRequestId(?AuditEntryResource_requestId $value): void {
        $this->getBackingStore()->set('requestId', $value);
    }

    /**
     * Sets the target property value. What it was done to
     * @param AuditTarget|null $value Value to set for the target property.
    */
    public function setTarget(?AuditTarget $value): void {
        $this->getBackingStore()->set('target', $value);
    }

    /**
     * Sets the userAgent property value. Client user agent of the change
     * @param AuditEntryResource_userAgent|null $value Value to set for the userAgent property.
    */
    public function setUserAgent(?AuditEntryResource_userAgent $value): void {
        $this->getBackingStore()->set('userAgent', $value);
    }

}
