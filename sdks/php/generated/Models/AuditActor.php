<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The actor of an Audit entry
*/
class AuditActor implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AuditActor and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AuditActor
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AuditActor {
        return new AuditActor();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'id' => fn(ParseNode $n) => $o->setId($n->getObjectValue([AuditActor_id::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AuditActorKind::class)),
            'name' => fn(ParseNode $n) => $o->setName($n->getObjectValue([AuditActor_name::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The actor's id (a User id or an API token id); null for the system
     * @return AuditActor_id|null
    */
    public function getId(): ?AuditActor_id {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || $val instanceof AuditActor_id) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the kind property value. The kind of actor; a staff member is shown to the customer as "Sphericon staff"
     * @return AuditActorKind|null
    */
    public function getKind(): ?AuditActorKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AuditActorKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the name property value. Display name snapshot taken when the entry was written
     * @return AuditActor_name|null
    */
    public function getName(): ?AuditActor_name {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || $val instanceof AuditActor_name) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('id', $this->getId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('name', $this->getName());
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
     * Sets the id property value. The actor's id (a User id or an API token id); null for the system
     * @param AuditActor_id|null $value Value to set for the id property.
    */
    public function setId(?AuditActor_id $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. The kind of actor; a staff member is shown to the customer as "Sphericon staff"
     * @param AuditActorKind|null $value Value to set for the kind property.
    */
    public function setKind(?AuditActorKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the name property value. Display name snapshot taken when the entry was written
     * @param AuditActor_name|null $value Value to set for the name property.
    */
    public function setName(?AuditActor_name $value): void {
        $this->getBackingStore()->set('name', $value);
    }

}
