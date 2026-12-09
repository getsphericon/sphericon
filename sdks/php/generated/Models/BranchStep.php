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
 * A Step that sends each Enrollment down the first of its paths whose Condition holds, on theContact's live data when the Enrollment reaches it (ADR 0124), and down `otherwise` when nonedoes. A Condition that is unknown for the Contact (an engagement count of a Destination that isnot tracked, ADR 0123, or a test of the Enrollment's own message that cannot be known, ADR 0122)before any holds sends it down `unknown`. The paths rejoin at the Stepafter the Branch.
*/
class BranchStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BranchStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BranchStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BranchStep {
        return new BranchStep();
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
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'otherwise' => fn(ParseNode $n) => $o->setOtherwise($n->getObjectValue([AutomationPath::class, 'createFromDiscriminatorValue'])),
            'paths' => fn(ParseNode $n) => $o->setPaths($n->getCollectionOfObjectValues([BranchPath::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(BranchStep_type::class)),
            'unknown' => fn(ParseNode $n) => $o->setUnknown($n->getObjectValue([AutomationPath::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The Step's id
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
     * Gets the otherwise property value. The path taken when no Condition holds
     * @return AutomationPath|null
    */
    public function getOtherwise(): ?AutomationPath {
        $val = $this->getBackingStore()->get('otherwise');
        if (is_null($val) || $val instanceof AutomationPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'otherwise'");
    }

    /**
     * Gets the paths property value. The paths, in the order their Conditions are tested
     * @return array<BranchPath>|null
    */
    public function getPaths(): ?array {
        $val = $this->getBackingStore()->get('paths');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, BranchPath::class);
            /** @var array<BranchPath>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paths'");
    }

    /**
     * Gets the type property value. The type property
     * @return BranchStep_type|null
    */
    public function getType(): ?BranchStep_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof BranchStep_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the unknown property value. The path taken when the first Condition that does not fail is unknown; present only on aBranch whose Conditions can be unknown
     * @return AutomationPath|null
    */
    public function getUnknown(): ?AutomationPath {
        $val = $this->getBackingStore()->get('unknown');
        if (is_null($val) || $val instanceof AutomationPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unknown'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('otherwise', $this->getOtherwise());
        $writer->writeCollectionOfObjectValues('paths', $this->getPaths());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeObjectValue('unknown', $this->getUnknown());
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
     * Sets the id property value. The Step's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the otherwise property value. The path taken when no Condition holds
     * @param AutomationPath|null $value Value to set for the otherwise property.
    */
    public function setOtherwise(?AutomationPath $value): void {
        $this->getBackingStore()->set('otherwise', $value);
    }

    /**
     * Sets the paths property value. The paths, in the order their Conditions are tested
     * @param array<BranchPath>|null $value Value to set for the paths property.
    */
    public function setPaths(?array $value): void {
        $this->getBackingStore()->set('paths', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param BranchStep_type|null $value Value to set for the type property.
    */
    public function setType(?BranchStep_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the unknown property value. The path taken when the first Condition that does not fail is unknown; present only on aBranch whose Conditions can be unknown
     * @param AutomationPath|null $value Value to set for the unknown property.
    */
    public function setUnknown(?AutomationPath $value): void {
        $this->getBackingStore()->set('unknown', $value);
    }

}
